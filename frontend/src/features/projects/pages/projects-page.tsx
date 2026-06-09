import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Button, Modal } from '@/components/ui';
import { ProjectList } from '../components/project-list';
import { CreateProjectForm } from '../components/create-project-form';
import { ProjectDetailPage } from './project-detail-page';
import { useProject } from '../hooks/use-projects';
import type { Project } from '../types';

interface ProjectsPageProps {
  onSelectProject?: (project: Project) => void;
}

export function ProjectsPage({ onSelectProject }: ProjectsPageProps) {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { data: project, isLoading } = useProject(id ?? '');

  const handleSelectProject = (project: Project) => {
    if (onSelectProject) {
      onSelectProject(project);
    } else {
      navigate(`/projects/${project.id}`);
    }
  };

  if (id) {
    if (isLoading) {
      return (
        <div className="flex justify-center py-12">
          <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      );
    }

    if (!project) {
      return (
        <div className="w-full">
          <p className="text-secondary-500">Project not found.</p>
          <Button variant="outline" onClick={() => navigate('/projects')} className="mt-4">
            Back to Projects
          </Button>
        </div>
      );
    }

    return <ProjectDetailPage project={project} onBack={() => navigate('/projects')} />;
  }

  return (
    <div className="w-full">
      <ProjectList
        onCreateProject={() => setShowCreateModal(true)}
        onSelectProject={handleSelectProject}
      />

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Project"
        size="xl"
      >
        <CreateProjectForm
          onSuccess={(createdProject) => {
            setShowCreateModal(false);
            handleSelectProject(createdProject);
          }}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>
    </div>
  );
}
