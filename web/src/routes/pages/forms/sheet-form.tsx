import PageContainer from '@/components/layout/page-container';
import SheetFormDemo from '@/features/forms/sheet-form-demo';

export function FormsSheetPage() {
  return (
    <PageContainer
      pageTitle='Sheet & Dialog Forms'
      pageDescription='Forms inside a Sheet and a Dialog, plus toast notification variants.'
    >
      <SheetFormDemo />
    </PageContainer>
  );
}