import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { formatDistanceToNow } from 'date-fns'
import {
  Activity,
  DatabaseZap,
  ExternalLink,
  LoaderCircle,
  Newspaper,
  Play,
  Radar,
  Waves,
} from 'lucide-react'
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { ConfigDrawer } from '@/components/config-drawer'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { TopNav } from '@/components/layout/top-nav'
import { ProfileDropdown } from '@/components/profile-dropdown'
import { Search } from '@/components/search'
import { Badge } from '@/components/ui/badge'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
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
import { toast } from 'sonner'

type DashboardSummary = {
  totalAssets: number
  p0Assets: number
  p1Assets: number
  totalEvents: number
  totalIndicators: number
  successfulRuns: number
  latestRunAt: string
  registeredSources: number
  eventTypeBreakdown: Record<string, number>
  priorityBreakdown: Record<string, number>
}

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

type FeedItem = {
  eventType: string
  industryName: string
  regionName: string
  companyName: string
  title: string
  summary: string
  content: string
  sourceName: string
  sourceUrl: string
  publishedAt: string
}

type PPIPoint = {
  periodValue: string
  value: number
}

type PPISnapshot = {
  periodValue: string
  publishedAt: string
  yoy?: number
  mom?: number
  purchaseYoy?: number
  purchaseMom?: number
  yoySeries: PPIPoint[]
  momSeries: PPIPoint[]
}

type TaskRunResponse = {
  assetCode: string
  status: string
  records: number
  message: string
}

export function Dashboard() {
  const queryClient = useQueryClient()
  const [selectedFeedItem, setSelectedFeedItem] = useState<FeedItem | null>(null)
  const summaryQuery = useQuery({
    queryKey: ['dashboard-summary'],
    queryFn: async () => {
      const { data } = await api.get<DashboardSummary>('/api/dashboard/summary')
      return data
    },
  })

  const assetsQuery = useQuery({
    queryKey: ['dashboard-assets'],
    queryFn: async () => {
      const { data } = await api.get<AssetStatus[]>('/api/dashboard/assets')
      return data
    },
  })

  const feedQuery = useQuery({
    queryKey: ['dashboard-feed'],
    queryFn: async () => {
      const { data } = await api.get<FeedItem[]>('/api/dashboard/feed?limit=8')
      return data
    },
  })

  const ppiQuery = useQuery({
    queryKey: ['dashboard-ppi'],
    queryFn: async () => {
      const { data } = await api.get<PPISnapshot>('/api/dashboard/ppi')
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
      void queryClient.invalidateQueries({ queryKey: ['dashboard-summary'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard-assets'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard-feed'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard-ppi'] })
    },
  })

  const summary = summaryQuery.data
  const assets = assetsQuery.data ?? []
  const feed = feedQuery.data ?? []
  const ppi = ppiQuery.data
  const chartData = Object.entries(summary?.eventTypeBreakdown ?? {}).map(
    ([name, value]) => ({ name, value })
  )
  const ppiTrendData =
    ppi?.yoySeries.map((point, index) => ({
      periodValue: point.periodValue,
      yoy: point.value,
      mom: ppi.momSeries[index]?.value,
    })) ?? []
  const highlightedAssets = assets.filter(
    (asset) => asset.priority === 'P0' || asset.priority === 'P1'
  )

  return (
    <>
      <Header>
        <TopNav links={topNav} />
        <div className='ms-auto flex items-center space-x-4'>
          <Search />
          <ThemeSwitch />
          <ConfigDrawer />
          <ProfileDropdown />
        </div>
      </Header>

      <Main>
        <div className='mb-2 flex items-center justify-between gap-4'>
          <div>
            <h1 className='text-2xl font-bold tracking-tight'>行业情报看板</h1>
            <p className='text-muted-foreground'>
              聚焦政策发布、行业新闻、企业舆情、融资并购和价格指标。
            </p>
          </div>
          <Badge variant='outline'>
            {summary?.latestRunAt
              ? `最近同步 ${formatDate(summary.latestRunAt)}`
              : '尚未执行采集'}
          </Badge>
        </div>

        <div className='grid gap-4 sm:grid-cols-2 xl:grid-cols-4'>
          <MetricCard
            title='监控资产'
            value={summary?.totalAssets ?? 0}
            description='配置清单中的数据资产总数'
            icon={Radar}
          />
          <MetricCard
            title='P0 核心资产'
            value={summary?.p0Assets ?? 0}
            description='政策、舆情、新闻、价格指数'
            icon={Waves}
          />
          <MetricCard
            title='累计事件'
            value={summary?.totalEvents ?? 0}
            description='已入库的事件流记录'
            icon={Newspaper}
          />
          <MetricCard
            title='累计指标'
            value={summary?.totalIndicators ?? 0}
            description='已入库的指标观测值'
            icon={DatabaseZap}
          />
        </div>

        <div className='mt-4 grid gap-4 xl:grid-cols-5'>
          <Card className='xl:col-span-3'>
            <CardHeader>
              <CardTitle>PPI 趋势</CardTitle>
              <CardDescription>
                最新月份 {ppi?.periodValue || '-'}，展示工业生产者出厂价格同比与环比
              </CardDescription>
            </CardHeader>
            <CardContent className='h-80'>
              <ResponsiveContainer width='100%' height='100%'>
                <LineChart data={ppiTrendData}>
                  <CartesianGrid strokeDasharray='3 3' vertical={false} />
                  <XAxis dataKey='periodValue' />
                  <YAxis />
                  <Tooltip />
                  <Legend />
                  <Line
                    type='monotone'
                    dataKey='yoy'
                    name='PPI同比'
                    stroke='var(--primary)'
                    strokeWidth={2}
                    dot={{ r: 3 }}
                  />
                  <Line
                    type='monotone'
                    dataKey='mom'
                    name='PPI环比'
                    stroke='hsl(var(--chart-2, 199 89% 48%))'
                    strokeWidth={2}
                    dot={{ r: 3 }}
                  />
                </LineChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>

          <Card className='xl:col-span-2'>
            <CardHeader>
              <CardTitle>PPI 快照</CardTitle>
              <CardDescription>国家统计局月度正式发布口径</CardDescription>
            </CardHeader>
            <CardContent className='space-y-4'>
              <div className='grid grid-cols-2 gap-4'>
                <StatBlock
                  label='出厂价格同比'
                  valueLabel={formatPercent(ppi?.yoy)}
                />
                <StatBlock
                  label='出厂价格环比'
                  valueLabel={formatPercent(ppi?.mom)}
                />
                <StatBlock
                  label='购进价格同比'
                  valueLabel={formatPercent(ppi?.purchaseYoy)}
                />
                <StatBlock
                  label='购进价格环比'
                  valueLabel={formatPercent(ppi?.purchaseMom)}
                />
              </div>
              <div className='rounded-lg border p-4 text-sm text-muted-foreground'>
                {ppi?.publishedAt
                  ? `发布时间 ${formatDate(ppi.publishedAt)}`
                  : '尚未采集到 PPI 正式数据'}
              </div>
            </CardContent>
          </Card>
        </div>

        <div className='mt-4 grid gap-4 xl:grid-cols-5'>
          <Card className='xl:col-span-3'>
            <CardHeader>
              <CardTitle>事件类型分布</CardTitle>
              <CardDescription>
                当前数据库中各类情报事件的累积数量
              </CardDescription>
            </CardHeader>
            <CardContent className='h-80'>
              <ResponsiveContainer width='100%' height='100%'>
                <BarChart data={chartData}>
                  <CartesianGrid strokeDasharray='3 3' vertical={false} />
                  <XAxis dataKey='name' />
                  <YAxis allowDecimals={false} />
                  <Tooltip />
                  <Bar dataKey='value' radius={[8, 8, 0, 0]} fill='var(--primary)' />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>

          <Card className='xl:col-span-2'>
            <CardHeader>
              <CardTitle>执行概览</CardTitle>
              <CardDescription>任务状态和优先级结构</CardDescription>
            </CardHeader>
            <CardContent className='space-y-6'>
              <div className='grid grid-cols-2 gap-4'>
                <StatBlock
                  label='成功运行'
                  valueLabel={String(summary?.successfulRuns ?? 0)}
                />
                <StatBlock
                  label='已注册采集器'
                  valueLabel={String(summary?.registeredSources ?? 0)}
                />
                <StatBlock
                  label='P1 重要资产'
                  valueLabel={String(summary?.p1Assets ?? 0)}
                />
                <StatBlock
                  label='P2 扩展资产'
                  valueLabel={String(
                    summary
                      ? summary.totalAssets - summary.p0Assets - summary.p1Assets
                      : 0
                  )}
                />
              </div>
              <div className='space-y-3'>
                <h3 className='text-sm font-medium'>核心监控范围</h3>
                <div className='flex flex-wrap gap-2'>
                  {highlightedAssets.map((asset) => (
                    <Badge key={asset.code} variant='secondary'>
                      {asset.priority} {asset.name}
                    </Badge>
                  ))}
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <div className='mt-4 grid gap-4 xl:grid-cols-5'>
          <Card className='xl:col-span-3'>
            <CardHeader>
              <CardTitle>资产状态</CardTitle>
              <CardDescription>
                以你的优先级和更新频率为主线，跟踪各项采集任务状态
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>资产</TableHead>
                    <TableHead>优先级</TableHead>
                    <TableHead>频率</TableHead>
                    <TableHead>覆盖</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead>操作</TableHead>
                    <TableHead className='text-right'>记录数</TableHead>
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
                      <TableCell>{asset.coverage.join(', ') || '-'}</TableCell>
                      <TableCell>
                        <div className='space-y-1'>
                          <StatusBadge status={asset.lastStatus} />
                          <div className='text-xs text-muted-foreground'>
                            {asset.lastFinishedAt
                              ? formatDate(asset.lastFinishedAt)
                              : '未执行'}
                          </div>
                        </div>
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
                      <TableCell className='text-right'>
                        {asset.lastRecordCount}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>

          <Card className='xl:col-span-2'>
            <CardHeader>
              <CardTitle>最新情报</CardTitle>
              <CardDescription>最近一次采集入库的事件流</CardDescription>
            </CardHeader>
            <CardContent className='space-y-4'>
              {feed.length === 0 ? (
                <div className='rounded-lg border border-dashed p-6 text-sm text-muted-foreground'>
                  还没有事件数据。先执行一次 `seed-demo` 或接入真实采集器。
                </div>
              ) : null}

              {feed.map((item) => (
                <div
                  key={`${item.sourceUrl}-${item.publishedAt}`}
                  className='space-y-2 rounded-lg border p-4'
                >
                  <div className='flex items-start justify-between gap-3'>
                    <div className='space-y-1'>
                      <button
                        type='button'
                        onClick={() => setSelectedFeedItem(item)}
                        className='text-left font-medium leading-tight hover:underline'
                      >
                        {item.title}
                      </button>
                      <div className='text-xs text-muted-foreground'>
                        {[item.industryName, item.regionName, item.companyName]
                          .filter(Boolean)
                          .join(' / ') || '未分类'}
                      </div>
                    </div>
                    <StatusBadge status={item.eventType} />
                  </div>
                  <p className='text-sm text-muted-foreground'>
                    {item.summary || '暂无摘要'}
                  </p>
                  <div className='flex items-center justify-between text-xs text-muted-foreground'>
                    <span>{item.sourceName}</span>
                    <span>{formatDate(item.publishedAt)}</span>
                  </div>
                </div>
              ))}
            </CardContent>
          </Card>
        </div>

        <Dialog
          open={Boolean(selectedFeedItem)}
          onOpenChange={(open) => !open && setSelectedFeedItem(null)}
        >
          <DialogContent className='max-w-3xl'>
            <DialogHeader>
              <DialogTitle>{selectedFeedItem?.title || '情报详情'}</DialogTitle>
              <DialogDescription>
                {selectedFeedItem
                  ? `${selectedFeedItem.sourceName} · ${formatDate(selectedFeedItem.publishedAt)}`
                  : ''}
              </DialogDescription>
            </DialogHeader>
            <div className='space-y-3 text-sm'>
              <div>
                <span className='font-medium'>正文：</span>
                <p className='mt-2 max-h-[50vh] overflow-auto rounded-md border bg-muted/30 p-3 leading-6 text-muted-foreground whitespace-pre-wrap'>
                  {selectedFeedItem?.content || selectedFeedItem?.summary || '暂无正文'}
                </p>
              </div>
              {selectedFeedItem?.sourceUrl ? (
                <div>
                  <a
                    href={selectedFeedItem.sourceUrl}
                    target='_blank'
                    rel='noreferrer'
                    className='inline-flex items-center gap-1 text-primary hover:underline'
                  >
                    查看原文
                    <ExternalLink className='h-4 w-4' />
                  </a>
                </div>
              ) : null}
            </div>
          </DialogContent>
        </Dialog>
      </Main>
    </>
  )
}

const topNav = [
  {
    title: '情报看板',
    href: '/',
    isActive: true,
    disabled: false,
  },
  {
    title: '事件中心',
    href: '/users',
    isActive: false,
    disabled: false,
  },
  {
    title: '采集任务',
    href: '/tasks',
    isActive: false,
    disabled: false,
  },
]

function MetricCard({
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

function StatBlock({
  label,
  valueLabel,
}: {
  label: string
  valueLabel: string
}) {
  return (
    <div className='rounded-lg border p-4'>
      <div className='text-xs text-muted-foreground'>{label}</div>
      <div className='mt-2 text-2xl font-semibold'>{valueLabel}</div>
    </div>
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
        success
      </Badge>
    )
  }
  if (status === 'not_run') {
    return <Badge variant='outline'>not_run</Badge>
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

function formatPercent(value?: number) {
  if (value === undefined || Number.isNaN(value)) {
    return '-'
  }
  return `${value > 0 ? '+' : ''}${value.toFixed(1)}%`
}
