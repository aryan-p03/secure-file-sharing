import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom"

import { ThemeProvider } from "@/components/theme-provider"
import RequireCrypto from "@/components/require-crypto"
import { AuthProvider } from "@/features/auth/context/auth-context"
import { CryptoProvider } from "@/features/crypto/context/crypto-context"

import Login from "@/features/auth/pages/Login"
import Register from "@/features/auth/pages/Register"
import Dashboard from "@/features/files/pages/Dashboard"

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
                <Route path="/dashboard" element={<Dashboard />} />
              </Route>
            </Routes>
          </BrowserRouter>
        </CryptoProvider>
      </AuthProvider>
    </ThemeProvider>
  )
}

export default App
