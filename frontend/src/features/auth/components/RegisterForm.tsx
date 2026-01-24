import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"

import type { RegisterSchema } from "@/features/auth/schemas/register.schema"
import { registerSchema } from "@/features/auth/schemas/register.schema"
import { useRegister } from "@/features/auth/hooks/useRegister"

import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"

export function RegisterForm() {
  const { register: submitRegister } = useRegister()

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterSchema>({
    resolver: zodResolver(registerSchema),
  })

  return (
    <form onSubmit={handleSubmit(submitRegister)} className="space-y-4">
      <div>
        <Input placeholder="Username" {...register("username")} />
        {errors.username && <p className="text-sm text-red-500">{errors.username.message}</p>}
      </div>

      <div>
        <Input placeholder="Email" {...register("email")} />
        {errors.email && <p className="text-sm text-red-500">{errors.email.message}</p>}
      </div>

      <div>
        <Input type="password" placeholder="Password" {...register("password")} />
        {errors.password && <p className="text-sm text-red-500">{errors.password.message}</p>}
      </div>

      <Button type="submit" className="w-full">
        Register
      </Button>
    </form>
  )
}
