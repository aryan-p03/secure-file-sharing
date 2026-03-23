import { useState } from "react"
import { Link } from "react-router-dom"
import { useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { Check, Eye, EyeOff, X } from "lucide-react"

import type { RegisterSchema } from "@/features/auth/schemas/register.schema"
import { registerSchema } from "@/features/auth/schemas/register.schema"
import { useRegister } from "@/features/auth/hooks/useRegister"

import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Field, FieldContent, FieldError, FieldLabel } from "@/components/ui/field"

export function RegisterForm() {
  const [showPassword, setShowPassword] = useState(false)
  const { register: submitRegister, isLoading } = useRegister()

  const {
    register,
    handleSubmit,
    setError,
    control,
    formState: { errors },
  } = useForm<RegisterSchema>({
    resolver: zodResolver(registerSchema),
  })

  const passwordValue = useWatch({ control, name: "password" }) ?? ""
  const passwordRequirements = [
    { label: "At least 8 characters", met: passwordValue.length >= 8 },
    { label: "One uppercase letter", met: /[A-Z]/.test(passwordValue) },
    { label: "One lowercase letter", met: /[a-z]/.test(passwordValue) },
    { label: "One digit", met: /[0-9]/.test(passwordValue) },
    { label: "One special character", met: /[^a-zA-Z0-9]/.test(passwordValue) },
  ]
  const allPasswordRequirementsMet = passwordRequirements.every((requirement) => requirement.met)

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
          <div className="relative">
            <Input
              id="register-password"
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
          <ul className="mt-2 space-y-1 text-sm">
            {passwordRequirements.map((requirement) => (
              <li
                key={requirement.label}
                className={
                  requirement.met
                    ? "flex items-center gap-2 text-emerald-600"
                    : "flex items-center gap-2 text-muted-foreground"
                }
              >
                {requirement.met ? (
                  <Check className="h-4 w-4" aria-hidden="true" />
                ) : (
                  <X className="h-4 w-4" aria-hidden="true" />
                )}
                <span>{requirement.label}</span>
              </li>
            ))}
          </ul>
          <FieldError errors={[errors.password]} />
        </FieldContent>
      </Field>

      <FieldError errors={[errors.root]} />

      <Button type="submit" className="w-full" disabled={isLoading || !allPasswordRequirementsMet}>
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
