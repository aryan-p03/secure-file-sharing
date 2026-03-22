import { Link } from "react-router-dom"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"

import { loginSchema } from "@/features/auth/schemas/login.schema"
import type { LoginSchema } from "@/features/auth/schemas/login.schema"
import { useLogin } from "@/features/auth/hooks/useLogin"

import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Field, FieldContent, FieldError, FieldLabel } from "@/components/ui/field"

export function LoginForm() {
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
          <Input
            id="login-password"
            type="password"
            aria-invalid={Boolean(errors.password)}
            {...register("password")}
          />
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
