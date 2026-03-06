import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
} from "@/components/ui/sidebar"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"
import { useTheme } from "@/components/theme-provider"

import {
  Check,
  ChevronRight,
  Folder,
  Monitor,
  Moon,
  Share2,
  Shield,
  Sun,
  Trash2,
} from "lucide-react"
import { FilesUserNav } from "./FilesUserNav"
import { Link, useLocation } from "react-router-dom"

export function FilesSidebar() {
  const { theme, setTheme } = useTheme()
  const ThemeIcon = theme === "dark" ? Moon : theme === "light" ? Sun : Monitor
  const location = useLocation()

  const isActivePath = (path: string) => location.pathname === path

  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton>
              <Shield />
              <span>Secure File Sharing</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Files</SidebarGroupLabel>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton asChild isActive={isActivePath("/files")}>
                <Link to="/files">
                  <Folder />
                  <span>My Files</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>

            <SidebarMenuItem>
              <SidebarMenuButton asChild isActive={isActivePath("/files/shared")}>
                <Link to="/files/shared">
                  <Share2 />
                  <span>Shared With Me</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>

            <SidebarMenuItem>
              <SidebarMenuButton asChild isActive={isActivePath("/files/shared-with-others")}>
                <Link to="/files/shared-with-others">
                  <Share2 />
                  <span>Shared With Others</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>

            <SidebarMenuItem>
              <SidebarMenuButton asChild isActive={isActivePath("/files/deleted")}>
                <Link to="/files/deleted">
                  <Trash2 />
                  <span>Recently Deleted</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <SidebarGroup className="p-0">
          <SidebarMenu>
            <Collapsible className="group/collapsible">
              <SidebarMenuItem>
                <CollapsibleTrigger asChild>
                  <SidebarMenuButton tooltip="Theme">
                    <ThemeIcon className="size-4" />
                    <span>Theme</span>
                    <ChevronRight className="ml-auto transition-transform duration-200 group-data-[state=open]/collapsible:rotate-90" />
                  </SidebarMenuButton>
                </CollapsibleTrigger>
                <CollapsibleContent>
                  <SidebarMenuSub>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        isActive={theme === "light"}
                        onClick={() => setTheme("light")}
                      >
                        <Sun />
                        <span>Light</span>
                        <Check
                          className={
                            theme === "light" ? "ml-auto size-4" : "ml-auto size-4 opacity-0"
                          }
                        />
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        isActive={theme === "dark"}
                        onClick={() => setTheme("dark")}
                      >
                        <Moon />
                        <span>Dark</span>
                        <Check
                          className={
                            theme === "dark" ? "ml-auto size-4" : "ml-auto size-4 opacity-0"
                          }
                        />
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        isActive={theme === "system"}
                        onClick={() => setTheme("system")}
                      >
                        <Monitor />
                        <span>System</span>
                        <Check
                          className={
                            theme === "system" ? "ml-auto size-4" : "ml-auto size-4 opacity-0"
                          }
                        />
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                  </SidebarMenuSub>
                </CollapsibleContent>
              </SidebarMenuItem>
            </Collapsible>
          </SidebarMenu>
        </SidebarGroup>
        <FilesUserNav />
      </SidebarFooter>
    </Sidebar>
  )
}
