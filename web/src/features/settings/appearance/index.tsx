import { ContentSection } from '../components/content-section'
import { AppearanceForm } from './appearance-form'

export function SettingsAppearance() {
  return (
    <ContentSection
      title='外观'
      desc='自定义系统的主题、字体和整体展示风格。'
    >
      <AppearanceForm />
    </ContentSection>
  )
}
