-- name: CountBusinessSolutions :one
SELECT COUNT(*) FROM buss_solution;

-- name: GetBusinessSolution :one
SELECT * FROM buss_solution
WHERE solution_cd = $1 LIMIT 1;

-- name: ListAllBusinessSolutions :many
SELECT * FROM buss_solution
ORDER BY display_seq;

-- name: ListBusinessSolutions :many
SELECT * FROM buss_solution
ORDER BY display_seq
OFFSET $1 LIMIT $2;

-- name: CreateBusinessSolution :one
INSERT INTO buss_solution (
  solution_cd, solution_name, solution_desc, solution_image, solution_status, display_seq
) VALUES (
  $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: UpdateBusinessSolution :exec
UPDATE buss_solution
  SET solution_name = $2,
      solution_desc = $3,
      solution_image = $4,
      solution_status = $5,
      display_seq = $6,
      last_upd_timestamp = now()
WHERE solution_cd = $1; 

-- name: DeleteBusinessSolution :exec
DELETE FROM buss_solution
WHERE solution_cd = $1;


-- name: CountBusinessSolutionGroups :one
SELECT COUNT(*) FROM buss_soln_group;

-- name: GetBusinessSolutionGroup :one
SELECT * FROM buss_soln_group
WHERE group_cd = $1 LIMIT 1;   

-- name: ListBusinessSolutionGroups :many
SELECT * FROM buss_soln_group
WHERE group_cd = $1
ORDER BY display_seq;

-- name: CreateBusinessSolutionGroup :one
INSERT INTO buss_soln_group (
  group_cd, group_name, group_desc, group_icon, solution_cd, display_seq
) VALUES (
  $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: UpdateBusinessSolutionGroup :exec
UPDATE buss_soln_group
  SET group_name = $2,
      group_desc = $3,
      group_icon = $4,
      solution_cd = $5,
      display_seq = $6,
      last_upd_timestamp = now()
WHERE group_cd = $1; 

-- name: DeleteBusinessSolutionGroup :exec
DELETE FROM buss_soln_group
WHERE group_cd = $1;

-- name: CountBusinessSolutionSubGroups :one
SELECT COUNT(*) FROM buss_soln_sub_grp;

-- name: GetBusinessSolutionSubGroup :one
SELECT * FROM buss_soln_sub_grp
WHERE sub_group_cd = $1 LIMIT 1;    

-- name: ListBusinessSolutionSubGroups :many
SELECT * FROM buss_soln_sub_grp
WHERE sub_group_cd = $1
ORDER BY display_seq;

-- name: CreateBusinessSolutionSubGroup :one
INSERT INTO buss_soln_sub_grp (
  sub_group_cd, sub_group_name, sub_group_desc, sub_group_icon, group_cd, solution_cd, display_seq
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;    

-- name: UpdateBusinessSolutionSubGroup :exec
UPDATE buss_soln_sub_grp
  SET sub_group_name = $2,
      sub_group_desc = $3,
      sub_group_icon = $4,     
      group_cd = $5,    
      solution_cd = $6,
      display_seq = $7,   
      last_upd_timestamp = now()
WHERE sub_group_cd = $1;

-- name: DeleteBusinessSolutionSubGroup :exec
DELETE FROM buss_soln_sub_grp
WHERE sub_group_cd = $1;

-- name: ListBusinessSolutionSubGroupsByGroup :many
SELECT * FROM buss_soln_sub_grp
WHERE group_cd = $1
ORDER BY display_seq;

-- name: ListBusinessSolutionSubGroupsBySolution :many
SELECT * FROM buss_soln_sub_grp
WHERE solution_cd = $1
ORDER BY display_seq;   

-- name: ListBusinessSolutionGroupsBySolution :many
SELECT * FROM buss_soln_group
WHERE solution_cd = $1
ORDER BY display_seq;   


