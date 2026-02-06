import { Button } from "@/components/ui/button"
import { useAuth } from "@/features/auth/context/auth-context"

export default function Dashboard() {
  const { user } = useAuth()

  return (
    <div className="p-10">
      <h1 className="text-xl mb-4">Dashboard</h1>

      {user ? (
        <div className="mb-6 space-y-1 text-sm">
          <p>
            <span className="font-medium">Username:</span> {user.username}
          </p>
          <p>
            <span className="font-medium">Email:</span> {user.email}
          </p>
          <p>
            <span className="font-medium">User ID:</span> {user.userId}
          </p>
        </div>
      ) : null}

      <Button variant="outline">Dashboard button</Button>
    </div>
  )
}
