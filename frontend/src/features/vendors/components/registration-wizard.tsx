import { useState } from 'react';
import { Button } from '@/components/ui';
import { getApiErrorMessage } from '@/lib/api';
import { useAuth } from '@/providers/auth-provider';
import { VendorProfileForm } from './vendor-profile-form';
import { ContactsManagement } from './contacts-management';
import { BankAccountsManagement } from './bank-accounts-management';
import { DocumentUpload } from './document-upload';
import { CatalogManagement } from './catalog-management';
import { VendorRegistrationStatus } from './vendor-registration-status';
import { useVendorProfile, useVendorCompleteness, useSubmitVendor } from '../hooks/use-vendor-profile';

const WIZARD_STEPS = [
  { id: 'profile', label: 'Company Info', description: 'Basic company information' },
  { id: 'contacts', label: 'Contacts', description: 'Contact persons' },
  { id: 'bank-accounts', label: 'Bank Accounts', description: 'Payment details' },
  { id: 'documents', label: 'Documents', description: 'Legal documents' },
  { id: 'catalog', label: 'Catalog', description: 'Materials & services' },
  { id: 'review', label: 'Review & Submit', description: 'Final review' },
] as const;

type WizardStep = typeof WIZARD_STEPS[number]['id'];

export function RegistrationWizard() {
  const { user } = useAuth();
  const vendorId = user?.vendorId ?? '';
  const [currentStep, setCurrentStep] = useState<WizardStep>('profile');

  const { data: vendor, isLoading: isLoadingProfile } = useVendorProfile(vendorId);
  const { data: completeness } = useVendorCompleteness(vendorId);
  const { mutate: submitVendor, isPending: isSubmitting, isSuccess: isSubmitted, error: submitError } = useSubmitVendor(vendorId);

  const currentStepIndex = WIZARD_STEPS.findIndex((s) => s.id === currentStep);

  const goToStep = (step: WizardStep) => {
    setCurrentStep(step);
  };

  const goNext = () => {
    const nextStep = WIZARD_STEPS[currentStepIndex + 1];
    if (currentStepIndex < WIZARD_STEPS.length - 1 && nextStep) {
      setCurrentStep(nextStep.id);
    }
  };

  const goPrevious = () => {
    const prevStep = WIZARD_STEPS[currentStepIndex - 1];
    if (currentStepIndex > 0 && prevStep) {
      setCurrentStep(prevStep.id);
    }
  };

  const handleSubmit = () => {
    submitVendor();
  };

  if (!vendorId) {
    return (
      <div className="text-center p-8">
        <p className="text-secondary-600">No vendor profile found. Please register first.</p>
      </div>
    );
  }

  if (isLoadingProfile) {
    return (
      <div className="flex items-center justify-center p-8">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (vendor && vendor.status !== 'draft') {
    return <VendorRegistrationStatus vendor={vendor} />;
  }

  return (
    <div className="space-y-6">
      {/* Step indicator */}
      <nav aria-label="Registration progress">
        <ol className="flex items-center gap-2 overflow-x-auto">
          {WIZARD_STEPS.map((step, index) => (
            <li key={step.id} className="flex items-center">
              <button
                type="button"
                onClick={() => goToStep(step.id)}
                className={`flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors ${
                  currentStep === step.id
                    ? 'bg-primary-100 text-primary-700'
                    : 'text-secondary-500 hover:bg-secondary-100 hover:text-secondary-700'
                }`}
              >
                <span
                  className={`flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ${
                    currentStep === step.id
                      ? 'bg-primary-600 text-white'
                      : 'bg-secondary-200 text-secondary-600'
                  }`}
                >
                  {index + 1}
                </span>
                <span className="hidden sm:inline">{step.label}</span>
              </button>
              {index < WIZARD_STEPS.length - 1 && (
                <svg className="h-4 w-4 text-secondary-300 mx-1" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                </svg>
              )}
            </li>
          ))}
        </ol>
      </nav>

      {/* Step content */}
      <div className="rounded-lg border border-secondary-200 bg-white p-6">
        {currentStep === 'profile' && (
          <div>
            <h2 className="mb-4 text-lg font-semibold text-secondary-900">Company Information</h2>
            <VendorProfileForm vendorId={vendorId} vendor={vendor} onSuccess={goNext} />
          </div>
        )}

        {currentStep === 'contacts' && (
          <div>
            <h2 className="mb-4 text-lg font-semibold text-secondary-900">Contact Persons</h2>
            <ContactsManagement vendorId={vendorId} />
          </div>
        )}

        {currentStep === 'bank-accounts' && (
          <div>
            <h2 className="mb-4 text-lg font-semibold text-secondary-900">Bank Accounts</h2>
            <BankAccountsManagement vendorId={vendorId} />
          </div>
        )}

        {currentStep === 'documents' && (
          <div>
            <h2 className="mb-4 text-lg font-semibold text-secondary-900">Legal & Compliance Documents</h2>
            <DocumentUpload vendorId={vendorId} />
          </div>
        )}

        {currentStep === 'catalog' && (
          <div>
            <h2 className="mb-4 text-lg font-semibold text-secondary-900">Material & Service Catalog</h2>
            <p className="mb-4 text-sm text-secondary-500">
              Optional: Add your materials and services to be discoverable by procurement teams.
            </p>
            <CatalogManagement vendorId={vendorId} />
          </div>
        )}

        {currentStep === 'review' && (
          <div className="space-y-6">
            <h2 className="text-lg font-semibold text-secondary-900">Review & Submit</h2>

            {/* Completeness indicators */}
            {completeness && (
              <div className="space-y-3">
                <h3 className="text-sm font-medium text-secondary-700">Submission Checklist</h3>
                <div className="space-y-2">
                  <ChecklistItem
                    label="Company profile complete"
                    complete={completeness.profileComplete}
                  />
                  <ChecklistItem
                    label="At least 1 contact added"
                    complete={completeness.hasContacts}
                  />
                  <ChecklistItem
                    label="At least 1 bank account added"
                    complete={completeness.hasBankAccounts}
                  />
                  <ChecklistItem
                    label="Required documents uploaded"
                    complete={completeness.hasDocuments}
                  />
                </div>

                {!completeness.isReady && completeness.missingFields.length > 0 && (
                  <div className="rounded-md bg-yellow-50 p-3">
                    <p className="text-sm font-medium text-yellow-800">Missing items:</p>
                    <ul className="mt-1 list-disc pl-4 text-sm text-yellow-700">
                      {completeness.missingFields.map((field) => (
                        <li key={field}>{field}</li>
                      ))}
                    </ul>
                  </div>
                )}
              </div>
            )}

            {isSubmitted && (
              <div className="rounded-md bg-green-50 p-4 text-center">
                <p className="font-medium text-green-800">Registration submitted successfully!</p>
                <p className="mt-1 text-sm text-green-600">Our team will review your submission.</p>
              </div>
            )}

            {submitError && (
              <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
                {getApiErrorMessage(submitError, 'Submission failed. Please check all required fields.')}
              </div>
            )}

            <Button
              onClick={handleSubmit}
              isLoading={isSubmitting}
              disabled={!completeness?.isReady || isSubmitted}
              className="w-full"
              size="lg"
            >
              Submit Registration
            </Button>
          </div>
        )}
      </div>

      {/* Navigation buttons */}
      <div className="flex justify-between">
        <Button
          variant="outline"
          onClick={goPrevious}
          disabled={currentStepIndex === 0}
        >
          Previous
        </Button>
        {currentStep !== 'review' && (
          <Button onClick={goNext}>
            Next
          </Button>
        )}
      </div>
    </div>
  );
}

function ChecklistItem({ label, complete }: { label: string; complete: boolean }) {
  return (
    <div className="flex items-center gap-2">
      {complete ? (
        <svg className="h-5 w-5 text-green-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
        </svg>
      ) : (
        <svg className="h-5 w-5 text-secondary-300" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01" />
        </svg>
      )}
      <span className={`text-sm ${complete ? 'text-green-700' : 'text-secondary-500'}`}>
        {label}
      </span>
    </div>
  );
}
