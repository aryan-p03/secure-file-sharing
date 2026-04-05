import http from 'k6/http';
import { check, fail } from 'k6';
import exec from 'k6/execution';
import { Counter, Rate, Trend } from 'k6/metrics';

const BASE_URL = __ENV.PERF_BASE_URL || 'http://localhost:8080';
const RUN_UPLOAD_FLOW = (__ENV.RUN_UPLOAD_FLOW || 'true') === 'true';
const RUN_DOWNLOAD_FLOW = (__ENV.RUN_DOWNLOAD_FLOW || 'true') === 'true';
const PERF_PROFILE = __ENV.PERF_PROFILE || 'low';
const PERF_EXECUTOR = __ENV.PERF_EXECUTOR || 'ramping-vus';
// Used as a durable tag for slicing historical runs in Grafana.
const TEST_RUN_ID = __ENV.PERF_TEST_RUN_ID || `${Date.now()}`;

const FIXTURE_DIR = __ENV.PERF_FIXTURE_DIR || '/work/testing/perf/backend/.fixtures';
const DATASET_VERSION = __ENV.PERF_DATASET_VERSION || 'v1';
const SEED_RUN_ID = __ENV.PERF_SEED_RUN_ID || `${Date.now()}`;

const ENDPOINTS = {
  LOGIN: 'POST /api/v1/auth/login',
  FILES_UPLOAD: 'POST /api/v1/files',
  FILES_LIST: 'GET /api/v1/files',
  FILE_METADATA: 'GET /api/v1/files/{fileId}',
  FILE_CONTENT: 'GET /api/v1/files/{fileId}/content',
};

const ACCESS_TOKEN_COOKIE = 'access_token';

const FILES = [
  { label: '256KB', slug: '256kb', filename: 'small_256kb.bin', bytes: 256 * 1024 },
  { label: '1MB', slug: '1mb', filename: 'medium_1mb.bin', bytes: 1 * 1024 * 1024 },
  { label: '5MB', slug: '5mb', filename: 'large_5mb.bin', bytes: 5 * 1024 * 1024 },
];

const SEEDABLE_FILES = FILES;
const FILE_BY_LABEL = Object.fromEntries(FILES.map((entry) => [entry.label, entry]));
const FILE_BY_SLUG = Object.fromEntries(FILES.map((entry) => [entry.slug, entry]));

const PROFILE_CONFIG = {
  smoke: {
    stages: ['5s', '20s', '5s'],
    duration: '30s',
    uploadUsers: { '256KB': 1, '1MB': 1, '5MB': 1 },
    downloadUsers: { '256KB': 1, '1MB': 1, '5MB': 1 },
    uploadRate: { '256KB': 1, '1MB': 1, '5MB': 1 },
    downloadRate: { '256KB': 1, '1MB': 1, '5MB': 1 },
  },
  low: {
    stages: ['10s', '40s', '10s'],
    duration: '1m',
    uploadUsers: { '256KB': 1, '1MB': 1, '5MB': 1 },
    downloadUsers: { '256KB': 1, '1MB': 1, '5MB': 1 },
    uploadRate: { '256KB': 1, '1MB': 1, '5MB': 1 },
    downloadRate: { '256KB': 1, '1MB': 1, '5MB': 1 },
  },
  moderate: {
    stages: ['15s', '75s', '15s'],
    duration: '1m45s',
    uploadUsers: { '256KB': 2, '1MB': 1, '5MB': 1 },
    downloadUsers: { '256KB': 2, '1MB': 1, '5MB': 1 },
    uploadRate: { '256KB': 2, '1MB': 1, '5MB': 1 },
    downloadRate: { '256KB': 2, '1MB': 1, '5MB': 1 },
  },
  stress: {
    stages: ['20s', '120s', '20s'],
    duration: '2m40s',
    uploadUsers: { '256KB': 3, '1MB': 2, '5MB': 2 },
    downloadUsers: { '256KB': 3, '1MB': 2, '5MB': 2 },
    uploadRate: { '256KB': 3, '1MB': 2, '5MB': 2 },
    downloadRate: { '256KB': 3, '1MB': 2, '5MB': 2 },
  },
};

const endpointLatency = new Trend('endpoint_latency', true);
const endpointErrorRate = new Rate('endpoint_error_rate');
const endpointRequests = new Counter('endpoint_requests');
const transferThroughputMBps = new Trend('transfer_throughput_mb_s', true);
const transferTimePerMB = new Trend('transfer_time_per_mb_s', true);
const flowDuration = new Trend('flow_duration_ms', true);
const flowErrorRate = new Rate('flow_error_rate');

const vuAuthState = {};
const scenarioContextCache = {};

const binaryFixtures = {};
for (const entry of FILES) {
  binaryFixtures[entry.label] = open(`${FIXTURE_DIR}/${entry.filename}`, 'b');
}

function toSizeLabel(str) {
  return String(str).toLowerCase();
}

function tag(profile, endpoint, sizeLabel = 'na') {
  return {
    profile,
    endpoint,
    file_size_label: toSizeLabel(sizeLabel),
    // Keeps each execution queryable by run id.
    test_run_id: TEST_RUN_ID,
  };
}

function metric(durationMs, profile, endpoint, ok, sizeLabel = 'na') {
  const tags = tag(profile, endpoint, sizeLabel);
  endpointLatency.add(durationMs, tags);
  endpointErrorRate.add(ok ? 0 : 1, tags);
  endpointRequests.add(1, tags);
}

function metricFlow(durationMs, profile, flow, sizeLabel, userTarget, ok) {
  const tags = {
    profile,
    flow,
    file_size_label: toSizeLabel(sizeLabel),
    user_target: String(userTarget),
    test_run_id: TEST_RUN_ID,
  };

  flowDuration.add(durationMs, tags);
  flowErrorRate.add(ok ? 0 : 1, tags);
}

function metricTransfer(durationMs, sizeBytes, profile, endpoint, direction, sizeLabel) {
  const sizeMB = sizeBytes / (1024 * 1024);
  if (durationMs <= 0 || sizeMB <= 0) {
    return;
  }

  const tags = {
    ...tag(profile, endpoint, sizeLabel),
    direction,
  };

  const seconds = durationMs / 1000;
  transferThroughputMBps.add(sizeMB / seconds, tags);
  transferTimePerMB.add(seconds / sizeMB, tags);
}

function jsonOrNull(res) {
  try {
    return res.json();
  } catch (_) {
    return null;
  }
}

function extractBearerToken(res, body) {
  const tokenFromBody = body?.token || body?.accessToken || body?.access_token;
  if (tokenFromBody) {
    return tokenFromBody;
  }

  const cookieEntries = res?.cookies?.[ACCESS_TOKEN_COOKIE];
  if (Array.isArray(cookieEntries) && cookieEntries.length > 0) {
    return cookieEntries[0]?.value || null;
  }

  return null;
}

function authHeaders(authState) {
  if (authState?.token) {
    return { Authorization: `Bearer ${authState.token}` };
  }

  return {};
}

function login(username, password, profile) {
  const res = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({ username, password }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: tag(profile, ENDPOINTS.LOGIN),
    },
  );

  const ok = check(res, { 'login status is 200': (r) => r.status === 200 });
  metric(res.timings.duration, profile, ENDPOINTS.LOGIN, ok);

  if (!ok) {
    fail(`login failed for user ${username}, status=${res.status}`);
  }

  const body = jsonOrNull(res);
  if (!body?.user?.userId) {
    fail(`login response missing user.userId for user ${username}`);
  }

  return {
    user: body.user,
    token: extractBearerToken(res, body),
  };
}

function registerIfMissing(user, profile) {
  const payload = {
    username: user.username,
    email: user.email,
    password: user.password,
    publicKey: user.publicKey,
    encryptedPrivateKey: user.encryptedPrivateKey,
    privateKeySalt: user.privateKeySalt,
    privateKeyIV: user.privateKeyIV,
  };

  const res = http.post(
    `${BASE_URL}/api/v1/auth/register`,
    JSON.stringify(payload),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: tag(profile, 'auth_register'),
    },
  );

  if (res.status === 201) {
    return jsonOrNull(res);
  }

  if (res.status === 409) {
    return login(user.username, user.password, profile);
  }

  fail(`register failed for user ${user.username}, status=${res.status}`);
}

function uploadFile(profile, sizeLabel, encryptedFileName, encryptedFileKey, fileHash, authState, credentials) {
  const fixture = FILE_BY_LABEL[sizeLabel];
  if (!fixture) {
    fail(`unsupported size label ${sizeLabel}`);
  }

  const payload = {
    file: http.file(binaryFixtures[sizeLabel], fixture.filename, 'application/octet-stream'),
    encryptedFileName,
    encryptedFileKey,
    fileHash,
  };

  const runRequest = (currentAuth) => {
    const res = http.post(`${BASE_URL}/api/v1/files`, payload, {
      headers: authHeaders(currentAuth),
      tags: tag(profile, ENDPOINTS.FILES_UPLOAD, sizeLabel),
    });

    const ok = check(res, {
      'upload status is 201': (r) => r.status === 201,
    });

    metric(res.timings.duration, profile, ENDPOINTS.FILES_UPLOAD, ok, sizeLabel);
    metricTransfer(res.timings.duration, fixture.bytes, profile, ENDPOINTS.FILES_UPLOAD, 'upload', sizeLabel);

    return { ok, status: res.status };
  };

  let requestAuth = authState;
  let result = runRequest(requestAuth);

  if (!result.ok && result.status === 401 && credentials) {
    requestAuth = reauthenticateVu(credentials.username, credentials.password, profile);
    result = runRequest(requestAuth);
  }

  if (!result.ok) {
    fail(`upload failed for size ${sizeLabel}, status=${result.status}`);
  }

  return requestAuth;
}

function listFiles(profile, page = 1, pageSize = 100, authState) {
  const res = http.get(`${BASE_URL}/api/v1/files?page=${page}&pageSize=${pageSize}`, {
    headers: authHeaders(authState),
    tags: tag(profile, ENDPOINTS.FILES_LIST),
  });

  const ok = check(res, { 'list files status is 200': (r) => r.status === 200 });
  metric(res.timings.duration, profile, ENDPOINTS.FILES_LIST, ok);

  if (!ok) {
    fail(`list files failed, status=${res.status}`);
  }

  return jsonOrNull(res);
}

function resolveSeededFileIDs(profile, encryptedNames, authState) {
  const remaining = new Set(encryptedNames);
  const resolvedByName = {};
  const pageSize = 100;
  let page = 1;

  // Resolve all seeded files in one paginated pass to avoid repeated list scans.
  while (remaining.size > 0) {
    const body = listFiles(profile, page, pageSize, authState);
    const items = body?.items || [];

    for (const item of items) {
      if (remaining.has(item.encryptedFileName) && item.fileId) {
        resolvedByName[item.encryptedFileName] = item.fileId;
        remaining.delete(item.encryptedFileName);
      }
    }

    if (!body?.pagination?.hasNextPage) {
      break;
    }

    page += 1;
  }

  if (remaining.size > 0) {
    fail(`could not resolve fileIds for encryptedFileNames=${Array.from(remaining).join(',')}`);
  }

  return resolvedByName;
}

function getFileMetadata(profile, fileId, sizeLabel, expectedSize, authState, credentials) {
  const runRequest = (currentAuth) => {
    const res = http.get(`${BASE_URL}/api/v1/files/${fileId}`, {
      headers: authHeaders(currentAuth),
      tags: tag(profile, ENDPOINTS.FILE_METADATA, sizeLabel),
    });

    const body = jsonOrNull(res);
    const ok = check(res, {
      'file metadata status is 200': (r) => r.status === 200,
      'file metadata has fileId': () => !!body?.fileId,
      'file metadata has expected size': () => Number(body?.sizeInBytes || 0) === expectedSize,
    });

    metric(res.timings.duration, profile, ENDPOINTS.FILE_METADATA, ok, sizeLabel);
    return { ok, status: res.status };
  };

  let requestAuth = authState;
  let result = runRequest(requestAuth);
  if (!result.ok && result.status === 401 && credentials) {
    requestAuth = reauthenticateVu(credentials.username, credentials.password, profile);
    result = runRequest(requestAuth);
  }

  if (!result.ok) {
    fail(`file metadata failed for fileId=${fileId}, status=${result.status}`);
  }

  return requestAuth;
}

function getFileContent(profile, fileId, sizeLabel, expectedSize, authState, credentials) {
  const runRequest = (currentAuth) => {
    const res = http.get(`${BASE_URL}/api/v1/files/${fileId}/content`, {
      headers: authHeaders(currentAuth),
      tags: tag(profile, ENDPOINTS.FILE_CONTENT, sizeLabel),
      responseType: 'binary',
    });

    const contentLength = Number(res.headers['Content-Length'] || 0);
    const ok = check(res, {
      'file content status is 200': (r) => r.status === 200,
      'file content length matches expected': () => contentLength === expectedSize,
    });

    metric(res.timings.duration, profile, ENDPOINTS.FILE_CONTENT, ok, sizeLabel);
    metricTransfer(res.timings.duration, expectedSize, profile, ENDPOINTS.FILE_CONTENT, 'download', sizeLabel);
    return { ok, status: res.status };
  };

  let requestAuth = authState;
  let result = runRequest(requestAuth);
  if (!result.ok && result.status === 401 && credentials) {
    requestAuth = reauthenticateVu(credentials.username, credentials.password, profile);
    result = runRequest(requestAuth);
  }

  if (!result.ok) {
    fail(`file content failed for fileId=${fileId}, status=${result.status}`);
  }

  return requestAuth;
}

function buildStages(target, profileName) {
  const profile = PROFILE_CONFIG[profileName];
  const [rampUp, hold, rampDown] = profile.stages;

  return [
    { duration: rampUp, target },
    { duration: hold, target },
    { duration: rampDown, target: 0 },
  ];
}

function parseScenarioContext() {
  const name = exec.scenario.name;
  if (scenarioContextCache[name]) {
    return scenarioContextCache[name];
  }

  const match = /^(upload|download)_([a-z0-9]+)$/.exec(name);
  if (!match) {
    fail(`unsupported scenario name ${name}`);
  }

  const flow = match[1];
  const file = FILE_BY_SLUG[match[2]];
  if (!file) {
    fail(`unsupported file slug in scenario ${name}`);
  }

  const profile = PROFILE_CONFIG[PERF_PROFILE];
  const userTarget = flow === 'upload' ? profile.uploadUsers[file.label] : profile.downloadUsers[file.label];

  if (!userTarget || userTarget <= 0) {
    fail(`missing user target for scenario ${name}`);
  }

  const context = { flow, file, userTarget };
  scenarioContextCache[name] = context;
  return context;
}

function getVuAuthKey(username) {
  return `${exec.scenario.name}:${exec.vu.idInTest}:${username}`;
}

function ensureVuAuthenticated(username, password, profile) {
  const key = getVuAuthKey(username);
  if (vuAuthState[key]) {
    return vuAuthState[key];
  }

  const auth = login(username, password, profile);
  vuAuthState[key] = auth;
  return auth;
}

function reauthenticateVu(username, password, profile) {
  delete vuAuthState[getVuAuthKey(username)];
  return ensureVuAuthenticated(username, password, profile);
}

function buildScenarios() {
  const scenarios = {};

  const profile = PROFILE_CONFIG[PERF_PROFILE];
  if (!profile) {
    fail(`unsupported PERF_PROFILE=${PERF_PROFILE}`);
  }

  const useConstantArrival = PERF_EXECUTOR === 'constant-arrival-rate';

  if (RUN_UPLOAD_FLOW) {
    for (const file of FILES) {
      const targetVUs = profile.uploadUsers[file.label];
      const targetRate = profile.uploadRate?.[file.label];
      if ((!useConstantArrival && !targetVUs) || (useConstantArrival && !targetRate)) {
        continue;
      }

      scenarios[`upload_${file.slug}`] = {
        exec: 'uploadBySizeFlow',
        ...(useConstantArrival
          ? {
              executor: 'constant-arrival-rate',
              rate: targetRate,
              timeUnit: '1s',
              duration: profile.duration,
              preAllocatedVUs: Math.max(4, targetVUs),
              maxVUs: Math.max(16, targetVUs * 6),
            }
          : {
              executor: 'ramping-vus',
              startVUs: 0,
              gracefulRampDown: '30s',
              stages: buildStages(targetVUs, PERF_PROFILE),
            }),
      };
    }
  }

  if (RUN_DOWNLOAD_FLOW) {
    for (const file of FILES) {
      const targetVUs = profile.downloadUsers[file.label];
      const targetRate = profile.downloadRate?.[file.label];
      if ((!useConstantArrival && !targetVUs) || (useConstantArrival && !targetRate)) {
        continue;
      }

      scenarios[`download_${file.slug}`] = {
        exec: 'downloadBySizeFlow',
        ...(useConstantArrival
          ? {
              executor: 'constant-arrival-rate',
              rate: targetRate,
              timeUnit: '1s',
              duration: profile.duration,
              preAllocatedVUs: Math.max(4, targetVUs),
              maxVUs: Math.max(16, targetVUs * 6),
            }
          : {
              executor: 'ramping-vus',
              startVUs: 0,
              gracefulRampDown: '30s',
              stages: buildStages(targetVUs, PERF_PROFILE),
            }),
      };
    }
  }

  return scenarios;
}

export const options = {
  scenarios: buildScenarios(),
  thresholds: {
    endpoint_error_rate: ['rate<0.05'],
    flow_error_rate: ['rate<0.05'],
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(50)', 'p(95)', 'max', 'count'],
};

export function setup() {
  const profile = 'setup';

  for (const entry of FILES) {
    if (!binaryFixtures[entry.label]) {
      fail(`missing fixture for size ${entry.label}`);
    }
  }

  const owner = {
    username: 'perf_owner',
    email: 'perf_owner@example.local',
    password: 'PerfPassword123!',
    publicKey: 'perf-owner-public-key',
    encryptedPrivateKey: 'perf-owner-encrypted-private-key',
    privateKeySalt: 'perf-owner-private-key-salt',
    privateKeyIV: 'perf-owner-private-key-iv',
  };

  const ownerAuth = registerIfMissing(owner, profile);
  const ownerSession = ownerAuth?.token ? ownerAuth : login(owner.username, owner.password, profile);

  const seededUploads = [];
  for (const entry of SEEDABLE_FILES) {
    const encryptedFileName = `seed-${DATASET_VERSION}-${SEED_RUN_ID}-${toSizeLabel(entry.label)}-name`;
    const encryptedFileKey = `seed-${DATASET_VERSION}-${toSizeLabel(entry.label)}-key`;
    const fileHash = `seed-${DATASET_VERSION}-${toSizeLabel(entry.label)}-hash`;

    uploadFile(profile, entry.label, encryptedFileName, encryptedFileKey, fileHash, ownerSession);
    seededUploads.push({ entry, encryptedFileName });
  }

  const seededIDs = resolveSeededFileIDs(
    profile,
    seededUploads.map((it) => it.encryptedFileName),
    ownerSession,
  );

  const filesBySize = {};
  for (const item of seededUploads) {
    const fileId = seededIDs[item.encryptedFileName];
    filesBySize[item.entry.label] = {
      fileId,
      sizeLabel: item.entry.label,
      encryptedFileName: item.encryptedFileName,
      bytes: item.entry.bytes,
    };
  }

  return {
    datasetVersion: DATASET_VERSION,
    users: {
      owner: ownerAuth.user,
      ownerCredentials: {
        username: owner.username,
        password: owner.password,
      },
    },
    filesBySize,
  };
}

export function uploadBySizeFlow(data) {
  const profile = PERF_PROFILE;
  const startedAt = Date.now();
  let ok = false;

  if (data.datasetVersion !== DATASET_VERSION) {
    fail(`dataset version mismatch: expected=${DATASET_VERSION}, got=${data.datasetVersion}`);
  }

  const context = parseScenarioContext();
  if (context.flow !== 'upload') {
    fail(`uploadBySizeFlow called from non-upload scenario ${exec.scenario.name}`);
  }

  let authState = ensureVuAuthenticated(data.users.ownerCredentials.username, data.users.ownerCredentials.password, profile);
  authState = uploadFile(
    profile,
    context.file.label,
    `run-${toSizeLabel(context.file.label)}-${exec.vu.idInTest}-${exec.scenario.iterationInTest}`,
    `run-key-${toSizeLabel(context.file.label)}-${exec.scenario.iterationInTest}`,
    `run-hash-${toSizeLabel(context.file.label)}-${exec.scenario.iterationInTest}`,
    authState,
    data.users.ownerCredentials,
  );

  ok = true;
  metricFlow(Date.now() - startedAt, profile, 'upload', context.file.label, context.userTarget, ok);
}

export function downloadBySizeFlow(data) {
  const profile = PERF_PROFILE;
  const startedAt = Date.now();
  let ok = false;

  if (data.datasetVersion !== DATASET_VERSION) {
    fail(`dataset version mismatch: expected=${DATASET_VERSION}, got=${data.datasetVersion}`);
  }

  const context = parseScenarioContext();
  if (context.flow !== 'download') {
    fail(`downloadBySizeFlow called from non-download scenario ${exec.scenario.name}`);
  }

  const seeded = data.filesBySize?.[context.file.label];
  if (!seeded?.fileId) {
    fail(`missing seeded file for size ${context.file.label}`);
  }

  // Use owner account for download to keep access deterministic without sharing setup.
  const credentials = data.users.ownerCredentials;
  let authState = ensureVuAuthenticated(credentials.username, credentials.password, profile);
  authState = getFileMetadata(profile, seeded.fileId, seeded.sizeLabel, seeded.bytes, authState, credentials);
  authState = getFileContent(profile, seeded.fileId, seeded.sizeLabel, seeded.bytes, authState, credentials);

  ok = true;
  metricFlow(Date.now() - startedAt, profile, 'download', context.file.label, context.userTarget, ok);
}

export function handleSummary(summary) {
  const profile = PROFILE_CONFIG[PERF_PROFILE] ? PERF_PROFILE : 'low';
  const matrix = FILES.map((file) => ({
    fileSize: file.label,
    uploadUsers: PROFILE_CONFIG[profile].uploadUsers[file.label],
    downloadUsers: PROFILE_CONFIG[profile].downloadUsers[file.label],
  }));

  return {
    'testing/perf/backend/results/summary.json': JSON.stringify(summary, null, 2),
    'testing/perf/backend/results/run-matrix.json': JSON.stringify(
      {
        testRunId: TEST_RUN_ID,
        profile,
        scenarios: Object.keys(options.scenarios),
        matrix,
      },
      null,
      2,
    ),
  };
}
