import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { RegisterForm } from "@/features/auth/components/RegisterForm"
import { ShieldCheck } from "lucide-react"

export default function Register() {
  return (
    <div className="relative min-h-svh overflow-hidden">
      <div className="pointer-events-none absolute inset-0 -z-10">
        <div className="absolute left-[-10%] top-[-10%] h-72 w-72 rounded-full bg-primary/10 blur-3xl" />
        <div className="absolute bottom-[-15%] right-[-5%] h-64 w-64 rounded-full bg-muted/60 blur-3xl" />
      </div>
      <div className="mx-auto flex min-h-svh max-w-6xl flex-col items-center justify-center gap-10 px-6 py-12 lg:flex-row">
        <div className="hidden max-w-md flex-col gap-4 lg:flex">
          <div className="flex items-center gap-3 text-primary">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary/10">
              <ShieldCheck className="size-5" />
            </div>
            <span className="text-sm font-semibold uppercase tracking-[0.18em] text-muted-foreground">
              End-to-end encryption
            </span>
          </div>
          <h1 className="text-3xl font-semibold tracking-tight">Create your secure workspace</h1>
          <p className="text-sm text-muted-foreground">
            Your files are encrypted by default, and only you control the keys.
          </p>
        </div>

        <Card className="w-full max-w-md gap-4 animate-in fade-in-0 slide-in-from-bottom-4 duration-500">
          <CardHeader className="space-y-1 pb-2">
            <CardTitle className="text-2xl">Create an account</CardTitle>
          </CardHeader>

          <CardContent>
            <RegisterForm />
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
