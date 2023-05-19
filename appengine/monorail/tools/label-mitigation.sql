-- FIX duplicated lable issues. crbug.com/monorail/12047
-- Here is the step to find all in use duplicated label and 
-- delet from Predefined issue labels list in monorail UI.

-- Step1: Find duplicated labels
Select COUNT(label), LOWER(label) 
  From LabelDef 
  WHERE project_id= ?
  GROUP BY LOWER(label) 
  HAVING COUNT(label)>1;


-- Step2: Copy the duplicated label list And  Predefined issue labels list to google spreadSheet
-- eg: 
--    A           B
--  dup1         la1
--  dup2         la2
--  dup3         la3
--  dup4         la4

-- Setp3: Use =LOWER(B:B) formulated to lower the issue labes 
-- then use =VLOOKUP(A1,D:D,1,0) to find the labels need to be remove from UI.