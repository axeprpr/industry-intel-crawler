import { AxiosError } from 'axios'
import { toast } from 'sonner'

export function handleServerError(error: unknown) {
  // eslint-disable-next-line no-console
  console.log(error)

  let errMsg = '请求处理失败'

  if (
    error &&
    typeof error === 'object' &&
    'status' in error &&
    Number(error.status) === 204
  ) {
    errMsg = '未找到对应内容'
  }

  if (error instanceof AxiosError) {
    const serverError = error.response?.data
    errMsg =
      serverError?.error ||
      serverError?.title ||
      error.message ||
      errMsg
  }

  toast.error(errMsg)
}
