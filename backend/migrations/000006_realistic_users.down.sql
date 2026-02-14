-- Remove all the realistic users (keeping real authenticated users)
DELETE FROM users WHERE email LIKE '%@company.com';