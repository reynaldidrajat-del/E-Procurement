import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select, Badge, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { contactSchema, type ContactFormValues, MAX_CONTACTS } from '../schemas/vendor-schema';
import {
  useVendorContacts,
  useCreateContact,
  useUpdateContact,
  useDeleteContact,
} from '../hooks/use-vendor-profile';
import type { VendorContact } from '../types';

const CONTACT_TYPE_OPTIONS = [
  { value: 'sales', label: 'Sales' },
  { value: 'finance', label: 'Finance' },
  { value: 'technical', label: 'Technical' },
  { value: 'legal', label: 'Legal' },
];

interface ContactsManagementProps {
  vendorId: string;
}

export function ContactsManagement({ vendorId }: ContactsManagementProps) {
  const { data: contacts, isLoading } = useVendorContacts(vendorId);
  const { mutate: createContact, isPending: isCreating } = useCreateContact(vendorId);
  const { mutate: updateContact, isPending: isUpdating } = useUpdateContact(vendorId);
  const { mutate: deleteContact } = useDeleteContact(vendorId);

  const [editingContact, setEditingContact] = useState<VendorContact | null>(null);
  const [showForm, setShowForm] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<ContactFormValues>({
    resolver: zodResolver(contactSchema),
    defaultValues: {
      name: '',
      position: '',
      email: '',
      phone: '',
      contactType: 'sales',
    },
  });

  const contactCount = contacts?.length ?? 0;
  const canAddMore = contactCount < MAX_CONTACTS;

  const openCreateForm = () => {
    setEditingContact(null);
    reset({ name: '', position: '', email: '', phone: '', contactType: 'sales' });
    setShowForm(true);
  };

  const openEditForm = (contact: VendorContact) => {
    setEditingContact(contact);
    reset({
      name: contact.name,
      position: contact.position ?? '',
      email: contact.email ?? '',
      phone: contact.phone ?? '',
      contactType: contact.contactType,
    });
    setShowForm(true);
  };

  const onSubmit = (data: ContactFormValues) => {
    if (editingContact) {
      updateContact(
        {
          contactId: editingContact.id,
          data: {
            name: data.name,
            position: data.position || undefined,
            email: data.email || undefined,
            phone: data.phone || undefined,
            contactType: data.contactType,
          },
        },
        {
          onSuccess: () => {
            setShowForm(false);
            setEditingContact(null);
            reset();
          },
        },
      );
    } else {
      createContact(
        {
          name: data.name,
          position: data.position || undefined,
          email: data.email || undefined,
          phone: data.phone || undefined,
          contactType: data.contactType,
        },
        {
          onSuccess: () => {
            setShowForm(false);
            reset();
          },
        },
      );
    }
  };

  const handleDelete = (contactId: string) => {
    if (window.confirm('Are you sure you want to remove this contact?')) {
      deleteContact(contactId);
    }
  };

  if (isLoading) {
    return <div className="animate-pulse rounded-md bg-secondary-100 p-4 h-32" />;
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-secondary-900">Contacts</h3>
          <p className="text-sm text-secondary-500">
            {contactCount}/{MAX_CONTACTS} contacts added. At least 1 required.
          </p>
        </div>
        {canAddMore && (
          <Button size="sm" variant="outline" onClick={openCreateForm}>
            Add Contact
          </Button>
        )}
      </div>

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>{editingContact ? 'Edit Contact' : 'Add Contact'}</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <Input
                  label="Name *"
                  placeholder="Contact name"
                  error={errors.name?.message}
                  {...register('name')}
                />
                <Select
                  label="Type *"
                  options={CONTACT_TYPE_OPTIONS}
                  error={errors.contactType?.message}
                  {...register('contactType')}
                />
                <Input
                  label="Position"
                  placeholder="Job title"
                  error={errors.position?.message}
                  {...register('position')}
                />
                <Input
                  label="Email"
                  type="email"
                  placeholder="contact@example.com"
                  error={errors.email?.message}
                  {...register('email')}
                />
                <Input
                  label="Phone"
                  type="tel"
                  placeholder="+62..."
                  error={errors.phone?.message}
                  {...register('phone')}
                />
              </div>
              <div className="flex gap-2">
                <Button type="submit" size="sm" isLoading={isCreating || isUpdating}>
                  {editingContact ? 'Update' : 'Add'}
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  onClick={() => { setShowForm(false); setEditingContact(null); }}
                >
                  Cancel
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {contacts && contacts.length > 0 && (
        <div className="space-y-2">
          {contacts.map((contact) => (
            <div
              key={contact.id}
              className="flex items-center justify-between rounded-md border border-secondary-200 p-3"
            >
              <div className="flex-1">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-secondary-900">{contact.name}</span>
                  <Badge variant={contact.contactType === 'sales' ? 'info' : 'default'}>
                    {contact.contactType}
                  </Badge>
                </div>
                <div className="mt-1 text-sm text-secondary-500">
                  {contact.position && <span>{contact.position}</span>}
                  {contact.email && <span className="ml-3">{contact.email}</span>}
                  {contact.phone && <span className="ml-3">{contact.phone}</span>}
                </div>
              </div>
              <div className="flex gap-1">
                <Button size="sm" variant="ghost" onClick={() => openEditForm(contact)}>
                  Edit
                </Button>
                <Button size="sm" variant="ghost" onClick={() => handleDelete(contact.id)}>
                  Remove
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}

      {contacts && contacts.length === 0 && !showForm && (
        <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center">
          <p className="text-sm text-secondary-500">No contacts added yet. Add at least one contact to proceed.</p>
        </div>
      )}
    </div>
  );
}
