/**
 * Fact Dictionary Types
 * 
 * TypeScript interfaces for the Course Enrollment domain facts.
 * These define the input variables available for use in decision rules.
 */

/**
 * Supported data types for fact variables
 */
export type FactDataType = 
  | 'string'
  | 'number'
  | 'boolean'
  | 'date'
  | 'array<string>';

/**
 * Individual fact variable definition
 */
export interface FactVariable {
  /** Variable name (e.g., "gpa", "status") */
  name: string;
  /** Data type for the variable */
  type: FactDataType;
  /** Human-readable description */
  description: string;
  /** Example value for reference */
  example?: string | number | boolean | string[];
  /** Possible enum values for string types */
  enumValues?: string[];
}

/**
 * Fact category containing related variables
 */
export interface FactCategory {
  /** Category name (e.g., "Student", "Course") */
  name: string;
  /** Path prefix for variables (e.g., "student", "course") */
  prefix: string;
  /** Icon name for the category (optional, for UI) */
  icon?: string;
  /** Description of the category */
  description: string;
  /** Variables within this category */
  variables: FactVariable[];
}

/**
 * Complete fact dictionary structure
 */
export interface FactDictionary {
  /** Schema version for future compatibility */
  version: string;
  /** Domain name */
  domain: string;
  /** All fact categories */
  categories: FactCategory[];
}

// =============================================================================
// DOMAIN-SPECIFIC INTERFACES (Course Enrollment)
// =============================================================================

/**
 * Student entity in the course enrollment domain
 */
export interface StudentFact {
  /** Unique student identifier */
  id: string;
  /** Grade Point Average (0.0 - 4.0) */
  gpa: number;
  /** Student enrollment status */
  status: 'Active' | 'Suspended';
  /** List of completed course IDs */
  completed_courses: string[];
  /** Total credits earned */
  total_credits: number;
}

/**
 * Course entity in the course enrollment domain
 */
export interface CourseFact {
  /** Unique course identifier */
  id: string;
  /** Maximum enrollment capacity */
  capacity: number;
  /** Current number of enrolled students */
  current_enrolled: number;
  /** List of prerequisite course IDs */
  prerequisites: string[];
}

/**
 * Context information for enrollment decisions
 */
export interface EnrollmentContext {
  /** Current semester (e.g., "Fall2024", "Spring2025") */
  semester: string;
  /** Whether the course time overlaps with student's schedule */
  is_overlap_time: boolean;
  /** Date of the enrollment request */
  request_date: Date;
}

/**
 * Complete input for enrollment decision rules
 */
export interface EnrollmentDecisionInput {
  student: StudentFact;
  course: CourseFact;
  context: EnrollmentContext;
}

// =============================================================================
// FACT DICTIONARY DATA
// =============================================================================

/**
 * Pre-defined fact dictionary for course enrollment domain
 */
export const ENROLLMENT_FACT_DICTIONARY: FactDictionary = {
  version: '1.0.0',
  domain: 'Course Enrollment',
  categories: [
    {
      name: 'Student',
      prefix: 'student',
      icon: 'user',
      description: 'Student information and academic records',
      variables: [
        {
          name: 'id',
          type: 'string',
          description: 'Unique student identifier',
          example: 'STU-2024-001',
        },
        {
          name: 'gpa',
          type: 'number',
          description: 'Grade Point Average (0.0 - 4.0 scale)',
          example: 3.5,
        },
        {
          name: 'status',
          type: 'string',
          description: 'Current enrollment status',
          example: 'Active',
          enumValues: ['Active', 'Suspended'],
        },
        {
          name: 'completed_courses',
          type: 'array<string>',
          description: 'List of completed course IDs',
          example: ['CS101', 'CS102', 'MATH201'],
        },
        {
          name: 'total_credits',
          type: 'number',
          description: 'Total credits earned to date',
          example: 45,
        },
      ],
    },
    {
      name: 'Course',
      prefix: 'course',
      icon: 'book',
      description: 'Course information and enrollment data',
      variables: [
        {
          name: 'id',
          type: 'string',
          description: 'Unique course identifier',
          example: 'CS301',
        },
        {
          name: 'capacity',
          type: 'number',
          description: 'Maximum enrollment capacity',
          example: 30,
        },
        {
          name: 'current_enrolled',
          type: 'number',
          description: 'Current number of enrolled students',
          example: 25,
        },
        {
          name: 'prerequisites',
          type: 'array<string>',
          description: 'Required prerequisite course IDs',
          example: ['CS101', 'CS102'],
        },
      ],
    },
    {
      name: 'Context',
      prefix: 'context',
      icon: 'calendar',
      description: 'Enrollment request context',
      variables: [
        {
          name: 'semester',
          type: 'string',
          description: 'Current academic semester',
          example: 'Fall2024',
        },
        {
          name: 'is_overlap_time',
          type: 'boolean',
          description: 'Whether course time conflicts with schedule',
          example: false,
        },
        {
          name: 'request_date',
          type: 'date',
          description: 'Date of the enrollment request',
          example: '2024-08-15',
        },
      ],
    },
  ],
};
