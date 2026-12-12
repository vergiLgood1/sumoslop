import PageContainer from '@/components/layout/page-container';
import AdvancedFormPatterns from '@/features/forms/advanced-form-patterns';

export function FormsAdvancedPage() {
  return (
    <PageContainer
      pageTitle='Advanced Forms'
      pageDescription='Async validation, linked fields, nested objects, dynamic arrays, and listeners.'
    >
      <AdvancedFormPatterns />
    </PageContainer>
  );
}