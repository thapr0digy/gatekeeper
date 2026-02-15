import { describe, it, expect } from 'bun:test';
import { Application, User } from './types';

describe('Application Type', () => {
  it('should support multiple owners', () => {
    const app: Application = {
      id: '123',
      name: 'Test App',
      description: 'Test application',
      app_type: 'custom',
      owner_ids: ['user1', 'user2'],
      owners: [
        {
          id: 'user1',
          email: 'user1@example.com',
          first_name: 'User',
          last_name: 'One',
          is_active: true,
          is_admin: false,
          created_at: '2024-01-01T00:00:00Z',
          updated_at: '2024-01-01T00:00:00Z'
        },
        {
          id: 'user2',
          email: 'user2@example.com',
          first_name: 'User',
          last_name: 'Two',
          is_active: true,
          is_admin: false,
          created_at: '2024-01-01T00:00:00Z',
          updated_at: '2024-01-01T00:00:00Z'
        }
      ],
      requires_approval: true,
      is_active: true,
      data_sensitivity: 'internal_business',
      tool_type: 'external',
      business_criticality: 'important',
      criticality_level: 'sensitive',
      max_access_duration_hours: 168,
      default_access_duration_hours: 24,
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z'
    };

    expect(app.owner_ids).toEqual(['user1', 'user2']);
    expect(app.owners).toHaveLength(2);
    expect(app.owners![0].email).toBe('user1@example.com');
    expect(app.owners![1].email).toBe('user2@example.com');
  });

  it('should handle empty owners array', () => {
    const app: Application = {
      id: '124',
      name: 'Test App No Owners',
      description: 'Test application with no owners',
      app_type: 'custom',
      owner_ids: [],
      requires_approval: false,
      is_active: true,
      data_sensitivity: 'public',
      tool_type: 'internal',
      business_criticality: 'nice_to_have',
      criticality_level: 'standard',
      max_access_duration_hours: 504,
      default_access_duration_hours: 168,
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z'
    };

    expect(app.owner_ids).toEqual([]);
    expect(app.owners).toBeUndefined();
  });
});