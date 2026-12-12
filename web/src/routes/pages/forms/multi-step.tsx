import PageContainer from '@/components/layout/page-container';
import MultiStepProductForm from '@/features/forms/multi-step-product-form';

export function FormsMultiStepPage() {
  return (
    <PageContainer
      pageTitle='Multi-Step Form'
      pageDescription='A three-step product form with per-step validation and a review step.'
    >
      <MultiStepProductForm />
    </PageContainer>
  );
}