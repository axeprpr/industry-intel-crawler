import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { formatDistanceToNow } from 'date-fns'
import { Activity, Clock3, LoaderCircle, Play, Waves } from 'lucide-react'
import { toast } from 'sonner'
import { ConfigDrawer } from '@/components/config-drawer'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ProfileDropdown } from '@/components/profile-dropdown'
import { Search } from '@/components/search'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { ThemeSwitch } from '@/components/theme-switch'
import { api } from '@/lib/api'

type AssetStatus = {
  code: string
  name: string
  priority: string
  updateFrequency: string
  storageModel: string
  coverage: string[]
  sourceCategories: string[]
  notes: string
  lastStatus: string
  lastFinishedAt: string
  lastRecordCount: number
}

type TaskRunResponse = {
  assetCode: string
  status: string
  records: number
  message: string
}

export function Tasks() {
  const queryClient = useQueryClient()

  const assetsQuery = useQuery({
    queryKey: ['dashboard-assets'],
    queryFn: async () => {
      const { data } = await api.get<AssetStatus[]>('/api/dashboard/assets')
      return data
    },
  })

  const runTaskMutation = useMutation({
    mutationFn: async (assetCode: string) => {
      const { data } = await api.post<TaskRunResponse>('/api/tasks/run', {
        assetCode,
      })
      return data
    },
    onSuccess: (data) => {
      toast.success(`已执行 ${data.assetCode}，写入 ${data.records} 条记录`)
      void queryClient.invalidateQueries({ queryKey: ['dashboard-assets'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard-summary'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard-feed'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard-ppi'] })
    },
  })

  const assets = assetsQuery.data ?? []
  const p0Assets = assets.filter((asset) => asset.priority === 'P0')
  const successAssets = assets.filter((asset) => asset.lastStatus === 'success')

  return (
    <>
      <Header fixed>
        <Search />
        <div className='ms-auto flex items-center space-x-4'>
          <ThemeSwitch />
          <ConfigDrawer />
          <ProfileDropdown />
        </div>
      </Header>

      <Main className='flex flex-1 flex-col gap-4 sm:gap-6'>
        <div className='flex flex-wrap items-end justify-between gap-3'>
          <div>
            <h2 className='text-2xl font-bold tracking-tight'>采集任务</h2>
            <p className='text-muted-foreground'>
              按后端已注册的数据资产管理采集任务，支持查看状态和立即执行。
            </p>
          </div>
          <Badge variant='outline'>后端驱动页面</Badge>
        </div>

        <div className='grid gap-4 md:grid-cols-3'>
          <TaskMetric
            title='任务总数'
            value={assets.length}
            description='来自后端资产清单'
            icon={Activity}
          />
          <TaskMetric
            title='P0 核心任务'
            value={p0Assets.length}
            description='优先保障的高价值数据链路'
            icon={Waves}
          />
          <TaskMetric
            title='最近成功任务'
            value={successAssets.length}
            description='至少成功执行过一次'
            icon={Clock3}
          />
        </div>

        <Card>
          <CardHeader>
            <CardTitle>任务清单</CardTitle>
            <CardDescription>
              每一项任务都直接对应后端采集器和入库逻辑，不再展示模板示例数据。
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>任务</TableHead>
                  <TableHead>优先级</TableHead>
                  <TableHead>更新频率</TableHead>
                  <TableHead>来源类型</TableHead>
                  <TableHead>最近状态</TableHead>
                  <TableHead>覆盖范围</TableHead>
                  <TableHead className='text-right'>记录数</TableHead>
                  <TableHead>操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {assets.map((asset) => (
                  <TableRow key={asset.code}>
                    <TableCell>
                      <div className='font-medium'>{asset.name}</div>
                      <div className='text-xs text-muted-foreground'>
                        {asset.code}
                      </div>
                    </TableCell>
                    <TableCell>
                      <PriorityBadge priority={asset.priority} />
                    </TableCell>
                    <TableCell>{asset.updateFrequency}</TableCell>
                    <TableCell className='max-w-48 text-sm text-muted-foreground'>
                      {asset.sourceCategories.join('、') || '-'}
                    </TableCell>
                    <TableCell>
                      <div className='space-y-1'>
                        <StatusBadge status={asset.lastStatus} />
                        <div className='text-xs text-muted-foreground'>
                          {asset.lastFinishedAt
                            ? formatDate(asset.lastFinishedAt)
                            : '尚未执行'}
                        </div>
                      </div>
                    </TableCell>
                    <TableCell className='max-w-48 text-sm text-muted-foreground'>
                      {asset.coverage.join('、') || '-'}
                    </TableCell>
                    <TableCell className='text-right'>
                      {asset.lastRecordCount}
                    </TableCell>
                    <TableCell>
                      <Button
                        size='sm'
                        variant='outline'
                        disabled={runTaskMutation.isPending}
                        onClick={() => runTaskMutation.mutate(asset.code)}
                      >
                        {runTaskMutation.isPending &&
                        runTaskMutation.variables === asset.code ? (
                          <LoaderCircle className='animate-spin' />
                        ) : (
                          <Play />
                        )}
                        立即执行
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      </Main>
    </>
  )
}

function TaskMetric({
  title,
  value,
  description,
  icon: Icon,
}: {
  title: string
  value: number
  description: string
  icon: typeof Activity
}) {
  return (
    <Card>
      <CardHeader className='flex flex-row items-center justify-between space-y-0 pb-2'>
        <CardTitle className='text-sm font-medium'>{title}</CardTitle>
        <Icon className='h-4 w-4 text-muted-foreground' />
      </CardHeader>
      <CardContent>
        <div className='text-2xl font-bold'>{value}</div>
        <p className='text-xs text-muted-foreground'>{description}</p>
      </CardContent>
    </Card>
  )
}

function PriorityBadge({ priority }: { priority: string }) {
  if (priority === 'P0') {
    return <Badge className='bg-red-600 text-white hover:bg-red-600'>P0</Badge>
  }
  if (priority === 'P1') {
    return <Badge className='bg-sky-600 text-white hover:bg-sky-600'>P1</Badge>
  }
  return <Badge variant='outline'>{priority}</Badge>
}

function StatusBadge({ status }: { status: string }) {
  if (status === 'success') {
    return (
      <Badge className='bg-emerald-600 text-white hover:bg-emerald-600'>
        成功
      </Badge>
    )
  }
  if (status === 'failed') {
    return <Badge variant='destructive'>失败</Badge>
  }
  if (status === 'not_run') {
    return <Badge variant='outline'>未执行</Badge>
  }
  return <Badge variant='secondary'>{status}</Badge>
}

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return formatDistanceToNow(date, { addSuffix: true })
}
