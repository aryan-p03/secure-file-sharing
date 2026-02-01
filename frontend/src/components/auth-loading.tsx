import { Skeleton } from "@/components/ui/skeleton"
import { Card, CardContent, CardHeader } from "@/components/ui/card"

export default function AuthLoading() {
  return (
    <div className="flex h-screen w-full items-center justify-center">
      <Card className="w-full max-w-xs">
        <CardHeader className="space-y-2">
          <Skeleton className="h-4 w-2/3" />
          <Skeleton className="h-4 w-1/2" />
        </CardHeader>
        <CardContent>
          <Skeleton className="aspect-video w-full rounded-md" />
        </CardContent>
      </Card>
    </div>
  )
}
