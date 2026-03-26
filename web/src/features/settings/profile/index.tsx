import { ContentSection } from '../components/content-section'
import { ProfileForm } from './profile-form'

export function SettingsProfile() {
  return (
    <ContentSection
      title='个人资料'
      desc='这里用于维护你在系统中的基础展示信息。'
    >
      <ProfileForm />
    </ContentSection>
  )
}
