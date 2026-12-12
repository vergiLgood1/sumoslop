import PageContainer from '@/components/layout/page-container';
import DemoForm from '@/components/forms/demo-form';

export function FormsBasicPage() {
  return (
    <PageContainer
      pageTitle='Basic Form'
      pageDescription='Every form input built with TanStack Form and shadcn/ui.'
    >
      <DemoForm />
    </PageContainer>
  );
}