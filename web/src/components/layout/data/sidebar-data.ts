import {
  LayoutDashboard,
  ListTodo,
  Newspaper,
  Settings,
  AudioWaveform,
  Command,
  GalleryVerticalEnd,
} from 'lucide-react'
import { type SidebarData } from '../types'

export const sidebarData: SidebarData = {
  user: {
    name: '情报运维台',
    email: 'ops@industry-intel.local',
    avatar: '/avatars/shadcn.jpg',
  },
  teams: [
    {
      name: '产业情报中台',
      logo: Command,
      plan: '采集控制台',
    },
    {
      name: '政策追踪',
      logo: GalleryVerticalEnd,
      plan: '核心优先级',
    },
    {
      name: '市场信号',
      logo: AudioWaveform,
      plan: '扩展优先级',
    },
  ],
  navGroups: [
    {
      title: '核心功能',
      items: [
        {
          title: '情报看板',
          url: '/',
          icon: LayoutDashboard,
        },
        {
          title: '事件中心',
          url: '/users',
          icon: Newspaper,
        },
        {
          title: '采集任务',
          url: '/tasks',
          icon: ListTodo,
        },
      ],
    },
    {
      title: '系统',
      items: [
        {
          title: '系统设置',
          icon: Settings,
          items: [
            {
              title: '系统设置',
              url: '/settings',
            },
          ],
        },
      ],
    },
  ],
}
