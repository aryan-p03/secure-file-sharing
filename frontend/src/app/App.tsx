import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom"

import { ThemeProvider } from "@/components/theme-provider"
import RequireCrypto from "@/components/require-crypto"
import { AuthProvider } from "@/features/auth/context/auth-context"
import { CryptoProvider } from "@/features/crypto/context/crypto-context"

import Login from "@/features/auth/pages/Login"
import Register from "@/features/auth/pages/Register"
import SharedWithMeFiles from "@/features/files/pages/SharedWithMeFiles"
import SharedWithOthersFiles from "@/features/files/pages/SharedWithOthersFiles"
import DeletedFiles from "@/features/files/pages/DeletedFiles"
import MyFiles from "@/features/files/pages/MyFiles"

function App() {
  return (
    <ThemeProvider defaultTheme="dark" storageKey="vite-ui-theme">
      <AuthProvider>
        <CryptoProvider>
          <BrowserRouter>
            <Routes>
              <Route path="/" element={<Navigate to="/login" />} />

              {/* public routes */}
              <Route path="/login" element={<Login />} />
              <Route path="/register" element={<Register />} />

              {/* protected routes */}
              <Route element={<RequireCrypto />}>
                <Route path="/files" element={<MyFiles />} />
                <Route path="/files/shared" element={<SharedWithMeFiles />} />
                <Route path="/files/shared-with-others" element={<SharedWithOthersFiles />} />
                <Route path="/files/deleted" element={<DeletedFiles />} />
              </Route>
            </Routes>
          </BrowserRouter>
        </CryptoProvider>
      </AuthProvider>
    </ThemeProvider>
  )
}

export default App
