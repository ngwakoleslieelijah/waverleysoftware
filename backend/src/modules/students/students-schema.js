const { z } = require('zod');

const StudentFilterSchema = z.object({
    name: z.string().optional(),
    className: z.string().optional(),
    section: z.string().optional(),
    roll: z.string().optional()
});

const AddStudentSchema = z.object({
    name: z.string().min(1, 'Name is required'),
    email: z.string().email('Invalid email format'),
    phone: z.string().min(10, 'Phone number must be at least 10 digits'),
    gender: z.enum(['male', 'female', 'other']),
    dob: z.string(),
    class: z.string().min(1, 'Class is required'),
    section: z.string().min(1, 'Section is required'),
    roll: z.string().min(1, 'Roll number is required'),
    fatherName: z.string().min(1, 'Father\'s name is required'),
    fatherPhone: z.string().min(10, 'Father\'s phone number must be at least 10 digits'),
    motherName: z.string().min(1, 'Mother\'s name is required'),
    motherPhone: z.string().min(10, 'Mother\'s phone number must be at least 10 digits'),
    guardianName: z.string().optional(),
    guardianPhone: z.string().optional(),
    relationOfGuardian: z.string().optional(),
    currentAddress: z.string().min(1, 'Current address is required'),
    permanentAddress: z.string().min(1, 'Permanent address is required'),
    admissionDate: z.string().optional()
});

const UpdateStudentSchema = AddStudentSchema.partial();

const StudentStatusSchema = z.object({
    status: z.boolean(),
});

module.exports = {
    StudentFilterSchema,
    AddStudentSchema,
    UpdateStudentSchema,
    StudentStatusSchema
};