import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"

import { loginSchema } from "@/features/auth/schemas/login.schema"
import type { LoginSchema } from "@/features/auth/schemas/login.schema"
import { useLogin } from "@/features/auth/hooks/useLogin"

import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"

export function LoginForm() {
  const { login: submitLogin } = useLogin()

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginSchema>({
    resolver: zodResolver(loginSchema),
  })

  return (
    <form onSubmit={handleSubmit(submitLogin)} className="space-y-4">
      <div>
        <Input placeholder="Username" {...register("username")} />
        {errors.username && <p className="text-sm text-red-500">{errors.username.message}</p>}
      </div>

      <div>
        <Input type="password" placeholder="Password" {...register("password")} />
        {errors.password && <p className="text-sm text-red-500">{errors.password.message}</p>}
      </div>

      <Button type="submit" className="w-full">
        Login
      </Button>
    </form>
  )
}
