import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { formatDistanceToNow } from 'date-fns'
import {
  Building2,
  ChevronLeft,
  ChevronRight,
  ExternalLink,
  Newspaper,
  Search as SearchIcon,
  Shapes,
} from 'lucide-react'
import { ConfigDrawer } from '@/components/config-drawer'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ProfileDropdown } from '@/components/profile-dropdown'
import { Search } from '@/components/search'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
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

export function Users() {
  const [keyword, setKeyword] = useState('')
  const [currentPage, setCurrentPage] = useState(1)
  const [selectedItem, setSelectedItem] = useState<FeedItem | null>(null)
  const pageSize = 10

  const feedQuery = useQuery({
    queryKey: ['event-center-feed'],
    queryFn: async () => {
      const { data } = await api.get<FeedItem[]>('/api/dashboard/feed?limit=500')
      return data
    },
  })

  const items = feedQuery.data ?? []
  const filteredItems = useMemo(() => {
    const normalized = keyword.trim().toLowerCase()
    if (!normalized) {
      return items
    }
    return items.filter((item) =>
      [
        item.title,
        item.summary,
        item.industryName,
        item.companyName,
        item.sourceName,
      ]
        .join(' ')
        .toLowerCase()
        .includes(normalized)
    )
  }, [items, keyword])

  useEffect(() => {
    setCurrentPage(1)
  }, [keyword])

  const totalPages = Math.max(1, Math.ceil(filteredItems.length / pageSize))
  const safeCurrentPage = Math.min(currentPage, totalPages)
  const pageStart = (safeCurrentPage - 1) * pageSize
  const pagedItems = filteredItems.slice(pageStart, pageStart + pageSize)

  const industryCount = new Set(
    filteredItems.map((item) => item.industryName).filter(Boolean)
  ).size
  const companyCount = new Set(
    filteredItems.map((item) => item.companyName).filter(Boolean)
  ).size
  const eventTypeCount = new Set(
    filteredItems.map((item) => item.eventType).filter(Boolean)
  ).size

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
            <h2 className='text-2xl font-bold tracking-tight'>事件中心</h2>
            <p className='text-muted-foreground'>
              这里展示后端最新入库的事件流，包括政策、新闻、舆情、企业动态和融资并购。
            </p>
          </div>
          <Badge variant='outline'>真实事件数据</Badge>
        </div>

        <div className='grid gap-4 md:grid-cols-3'>
          <EventMetric
            title='事件总数'
            value={filteredItems.length}
            description='当前筛选结果中的事件条目'
            icon={Newspaper}
          />
          <EventMetric
            title='覆盖行业'
            value={industryCount}
            description='事件中识别出的行业数量'
            icon={Shapes}
          />
          <EventMetric
            title='涉及企业'
            value={companyCount}
            description='事件中识别出的企业数量'
            icon={Building2}
          />
        </div>

        <Card>
          <CardHeader>
            <CardTitle>事件列表</CardTitle>
            <CardDescription>
              数据来自后端事件流表，不再使用模板里的用户列表示例。
            </CardDescription>
          </CardHeader>
          <CardContent className='space-y-4'>
            <div className='relative max-w-md'>
              <SearchIcon className='pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground' />
              <Input
                value={keyword}
                onChange={(event) => setKeyword(event.target.value)}
                className='pl-9'
                placeholder='按标题、摘要、行业、企业或来源搜索'
              />
            </div>

            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className='w-[40%]'>标题</TableHead>
                  <TableHead>事件类型</TableHead>
                  <TableHead className='w-[20%]'>行业 / 企业</TableHead>
                  <TableHead className='w-[20%]'>来源</TableHead>
                  <TableHead>发布时间</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {filteredItems.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={5} className='h-24 text-center'>
                      没有匹配的事件。
                    </TableCell>
                  </TableRow>
                ) : null}

                {pagedItems.map((item) => (
                  <TableRow key={`${item.sourceUrl}-${item.publishedAt}`}>
                    <TableCell className='max-w-xl align-top whitespace-normal'>
                      <div className='space-y-1'>
                        <button
                          type='button'
                          onClick={() => setSelectedItem(item)}
                          className='line-clamp-2 text-left font-medium hover:underline'
                          title={item.title}
                        >
                          {item.title}
                        </button>
                        <div className='line-clamp-2 break-words text-sm text-muted-foreground'>
                          {item.summary || '暂无摘要'}
                        </div>
                      </div>
                    </TableCell>
                    <TableCell>
                      <EventTypeBadge eventType={item.eventType} />
                    </TableCell>
                    <TableCell className='max-w-[260px] align-top break-words text-sm text-muted-foreground whitespace-normal'>
                      {[item.industryName, item.companyName]
                        .filter(Boolean)
                        .join(' / ') || '未分类'}
                    </TableCell>
                    <TableCell className='max-w-[260px] align-top break-words text-sm text-muted-foreground whitespace-normal'>
                      <div className='line-clamp-1'>{item.sourceName}</div>
                      <div className='line-clamp-1'>{item.regionName || '中国'}</div>
                    </TableCell>
                    <TableCell className='text-sm text-muted-foreground'>
                      {formatDate(item.publishedAt)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>

            <div className='flex flex-wrap items-center justify-between gap-3'>
              <div className='text-xs text-muted-foreground'>
                事件类型数：{eventTypeCount}，数据源返回上限：500 条。
              </div>
              <div className='flex items-center gap-2'>
                <Button
                  variant='outline'
                  size='sm'
                  onClick={() => setCurrentPage((prev) => Math.max(1, prev - 1))}
                  disabled={safeCurrentPage <= 1}
                >
                  <ChevronLeft className='mr-1 h-4 w-4' />
                  上一页
                </Button>
                <span className='text-sm text-muted-foreground'>
                  第 {safeCurrentPage} / {totalPages} 页
                </span>
                <Button
                  variant='outline'
                  size='sm'
                  onClick={() =>
                    setCurrentPage((prev) => Math.min(totalPages, prev + 1))
                  }
                  disabled={safeCurrentPage >= totalPages}
                >
                  下一页
                  <ChevronRight className='ml-1 h-4 w-4' />
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        <Dialog open={Boolean(selectedItem)} onOpenChange={(open) => !open && setSelectedItem(null)}>
          <DialogContent className='max-w-3xl'>
            <DialogHeader>
              <DialogTitle>{selectedItem?.title || '事件详情'}</DialogTitle>
              <DialogDescription>
                {selectedItem
                  ? `${selectedItem.sourceName} · ${selectedItem.regionName || '中国'} · ${formatDate(selectedItem.publishedAt)}`
                  : ''}
              </DialogDescription>
            </DialogHeader>
            <div className='space-y-3 text-sm'>
              <div>
                <span className='font-medium'>事件类型：</span>
                {selectedItem ? (
                  <span className='ml-2 align-middle'>
                    <EventTypeBadge eventType={selectedItem.eventType} />
                  </span>
                ) : (
                  '-'
                )}
              </div>
              <div>
                <span className='font-medium'>行业 / 企业：</span>
                <span className='ml-2 break-words text-muted-foreground'>
                  {selectedItem
                    ? [selectedItem.industryName, selectedItem.companyName]
                        .filter(Boolean)
                        .join(' / ') || '未分类'
                    : '-'}
                </span>
              </div>
              <div>
                <div className='mb-1 font-medium'>正文</div>
                <p className='rounded-md border bg-muted/30 p-3 leading-6 text-muted-foreground'>
                  {selectedItem?.content || selectedItem?.summary || '暂无正文'}
                </p>
              </div>
              {selectedItem?.sourceUrl ? (
                <div>
                  <a
                    href={selectedItem.sourceUrl}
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

function EventMetric({
  title,
  value,
  description,
  icon: Icon,
}: {
  title: string
  value: number
  description: string
  icon: typeof Newspaper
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

function EventTypeBadge({ eventType }: { eventType: string }) {
  const labelMap: Record<string, string> = {
    policy: '政策',
    industry_news: '行业新闻',
    company_sentiment: '企业舆情',
    company_update: '企业动态',
    funding_mna: '融资并购',
  }
  return <Badge variant='secondary'>{labelMap[eventType] ?? eventType}</Badge>
}

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return formatDistanceToNow(date, { addSuffix: true })
}
