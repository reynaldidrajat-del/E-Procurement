import { useState } from 'react';
import { Modal } from '@/components/ui';
import { UserList } from '../components/user-list';
import { CreateUserForm } from '../components/create-user-form';
import { EditUserForm } from '../components/edit-user-form';
import type { User } from '../types';

export function UsersPage() {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [editingUser, setEditingUser] = useState<User | null>(null);

  return (
    <div className="w-full">
      <UserList
        onCreateUser={() => setShowCreateModal(true)}
        onEditUser={(user) => setEditingUser(user)}
      />

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create User"
        size="xl"
      >
        <CreateUserForm
          onSuccess={() => setShowCreateModal(false)}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>

      <Modal
        isOpen={editingUser !== null}
        onClose={() => setEditingUser(null)}
        title="Edit User"
        size="xl"
      >
        {editingUser && (
          <EditUserForm
            user={editingUser}
            onSuccess={() => setEditingUser(null)}
            onCancel={() => setEditingUser(null)}
          />
        )}
      </Modal>
    </div>
  );
}
