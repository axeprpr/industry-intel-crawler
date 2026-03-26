import { ContentSection } from '../components/content-section'
import { AccountForm } from './account-form'

export function SettingsAccount() {
  return (
    <ContentSection
      title='账户设置'
      desc='更新账户偏好，包括语言和时区等信息。'
    >
      <AccountForm />
    </ContentSection>
  )
}
