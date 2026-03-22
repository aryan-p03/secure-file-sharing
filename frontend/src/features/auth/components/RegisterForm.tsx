import { Link } from "react-router-dom"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"

import type { RegisterSchema } from "@/features/auth/schemas/register.schema"
import { registerSchema } from "@/features/auth/schemas/register.schema"
import { useRegister } from "@/features/auth/hooks/useRegister"

import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Field, FieldContent, FieldError, FieldLabel } from "@/components/ui/field"

export function RegisterForm() {
  const { register: submitRegister, isLoading } = useRegister()

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<RegisterSchema>({
    resolver: zodResolver(registerSchema),
  })

  return (
    <form onSubmit={handleSubmit((data) => submitRegister(data, setError))} className="space-y-6">
      <Field>
        <FieldLabel htmlFor="register-username">Username</FieldLabel>
        <FieldContent>
          <Input
            id="register-username"
            aria-invalid={Boolean(errors.username)}
            {...register("username")}
          />
          <FieldError errors={[errors.username]} />
        </FieldContent>
      </Field>

      <Field>
        <FieldLabel htmlFor="register-email">Email</FieldLabel>
        <FieldContent>
          <Input id="register-email" aria-invalid={Boolean(errors.email)} {...register("email")} />
          <FieldError errors={[errors.email]} />
        </FieldContent>
      </Field>

      <Field>
        <FieldLabel htmlFor="register-password">Password</FieldLabel>
        <FieldContent>
          <Input
            id="register-password"
            type="password"
            aria-invalid={Boolean(errors.password)}
            {...register("password")}
          />
          <FieldError errors={[errors.password]} />
        </FieldContent>
      </Field>

      <FieldError errors={[errors.root]} />

      <Button type="submit" className="w-full" disabled={isLoading}>
        {isLoading ? "Registering..." : "Create account"}
      </Button>

      <p className="text-center text-sm text-muted-foreground">
        Already have an account?{" "}
        <Link
          to="/login"
          className="font-medium text-primary underline underline-offset-4 hover:opacity-80"
        >
          Sign in
        </Link>
      </p>
    </form>
  )
}
