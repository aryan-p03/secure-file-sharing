import { useState } from "react"
import { Link } from "react-router-dom"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { Eye, EyeOff } from "lucide-react"

import { loginSchema } from "@/features/auth/schemas/login.schema"
import type { LoginSchema } from "@/features/auth/schemas/login.schema"
import { useLogin } from "@/features/auth/hooks/useLogin"

import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Field, FieldContent, FieldError, FieldLabel } from "@/components/ui/field"

export function LoginForm() {
  const [showPassword, setShowPassword] = useState(false)
  const { login: submitLogin, isLoading } = useLogin()

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<LoginSchema>({
    resolver: zodResolver(loginSchema),
  })

  return (
    <form onSubmit={handleSubmit((data) => submitLogin(data, setError))} className="space-y-6">
      <Field>
        <FieldLabel htmlFor="login-username">Username</FieldLabel>
        <FieldContent>
          <Input
            id="login-username"
            aria-invalid={Boolean(errors.username)}
            {...register("username")}
          />
          <FieldError errors={[errors.username]} />
        </FieldContent>
      </Field>

      <Field>
        <FieldLabel htmlFor="login-password">Password</FieldLabel>
        <FieldContent>
          <div className="relative">
            <Input
              id="login-password"
              type={showPassword ? "text" : "password"}
              className="pr-10"
              aria-invalid={Boolean(errors.password)}
              {...register("password")}
            />
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="absolute right-1 top-1/2 h-7 w-7 -translate-y-1/2"
              onClick={() => setShowPassword((prev) => !prev)}
              aria-label={showPassword ? "Hide password" : "Show password"}
              aria-pressed={showPassword}
            >
              {showPassword ? <EyeOff /> : <Eye />}
            </Button>
          </div>
          <FieldError errors={[errors.password]} />
        </FieldContent>
      </Field>

      <FieldError errors={[errors.root]} />

      <Button type="submit" className="w-full" disabled={isLoading}>
        {isLoading ? "Logging in..." : "Sign in"}
      </Button>

      <p className="text-center text-sm text-muted-foreground">
        Don&apos;t have an account?{" "}
        <Link
          to="/register"
          className="font-medium text-primary underline underline-offset-4 hover:opacity-80"
        >
          Sign up
        </Link>
      </p>
    </form>
  )
}
