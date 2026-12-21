import { createRouter, type RouterHistory } from "vue-router";

import AdminLayout from "@/pages/admin/AdminLayout.vue";
import MeetingTypesPage from "@/pages/admin/MeetingTypesPage.vue";
import PersonalTimePage from "@/pages/admin/PersonalTimePage.vue";
import SettingsPage from "@/pages/admin/SettingsPage.vue";
import UpcomingMeetingsPage from "@/pages/admin/UpcomingMeetingsPage.vue";
import CalendarPage from "@/pages/CalendarPage.vue";
import HomePage from "@/pages/HomePage.vue";

export function createAppRouter(history: RouterHistory) {
  return createRouter({
    history,
    routes: [
      { path: "/", name: "home", component: HomePage },
      { path: "/book/:slug", name: "calendar", component: CalendarPage },
      {
        path: "/admin",
        component: AdminLayout,
        children: [
          { path: "", name: "admin-upcoming", component: UpcomingMeetingsPage },
          { path: "meeting-types", name: "admin-meeting-types", component: MeetingTypesPage },
          { path: "personal-time", name: "admin-personal-time", component: PersonalTimePage },
          { path: "settings", name: "admin-settings", component: SettingsPage },
        ],
      },
    ],
  });
}
