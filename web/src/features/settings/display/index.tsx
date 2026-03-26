import { ContentSection } from '../components/content-section'
import { DisplayForm } from './display-form'

export function SettingsDisplay() {
  return (
    <ContentSection
      title='显示'
      desc='按需开关界面模块，控制系统中展示哪些内容。'
    >
      <DisplayForm />
    </ContentSection>
  )
}
