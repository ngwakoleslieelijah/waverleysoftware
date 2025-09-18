const express = require("express");
const router = express.Router();
const { validateRequest } = require("../../utils");
const { checkApiAccess, isUserAdmin } = require("../../middlewares");
const studentController = require("./students-controller");
const {
    StudentFilterSchema,
    AddStudentSchema,
    UpdateStudentSchema,
    StudentStatusSchema
} = require("./students-schema");

// Get all students with optional filters
router.get(
    "",
    checkApiAccess,
    validateRequest(StudentFilterSchema),
    studentController.handleGetAllStudents
);

// Get student details by ID
router.get(
    "/:id",
    checkApiAccess,
    studentController.handleGetStudentDetail
);

// Add new student
router.post(
    "",
    checkApiAccess,
    isUserAdmin,
    validateRequest(AddStudentSchema),
    studentController.handleAddStudent
);

// Update student
router.put(
    "/:id",
    checkApiAccess,
    isUserAdmin,
    validateRequest(UpdateStudentSchema),
    studentController.handleUpdateStudent
);

// Change student status (activate/deactivate)
router.post(
    "/:id/status",
    checkApiAccess,
    isUserAdmin,
    validateRequest(StudentStatusSchema),
    studentController.handleStudentStatus
);

module.exports = router;