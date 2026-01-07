
CREATE TABLE public.buss_solution (
	solution_cd varchar NOT NULL,
	solution_name varchar NOT NULL,
	solution_desc varchar NULL,
	solution_image varchar NULL,
	solution_status varchar NOT NULL,
	display_seq int4 NOT NULL,
	created_timestamp timestamp DEFAULT now() NULL,
	last_upd_timestamp timestamp DEFAULT now() NULL,
	object_uuid varchar DEFAULT gen_random_uuid() NULL,
	CONSTRAINT buss_solution_pkey PRIMARY KEY (solution_cd)
);


CREATE TABLE public.buss_soln_group (
	group_cd varchar NOT NULL,
	group_name varchar NOT NULL,
	group_desc varchar NULL,
	group_icon varchar NULL,
	solution_cd varchar NOT NULL,
	created_timestamp timestamp DEFAULT now() NULL,
	last_upd_timestamp timestamp DEFAULT now() NULL,
	object_uuid varchar DEFAULT gen_random_uuid() NULL,
	display_seq int4 NULL,
	CONSTRAINT buss_soln_group_pkey PRIMARY KEY (group_cd),
	CONSTRAINT buss_soln_group_solution_cd_fkey FOREIGN KEY (solution_cd) REFERENCES public.buss_solution(solution_cd)
);

CREATE TABLE public.buss_soln_sub_grp (
	sub_group_cd varchar NOT NULL,
	sub_group_name varchar NOT NULL,
	sub_group_desc varchar NULL,
	sub_group_icon varchar NULL,
	group_cd varchar NOT NULL,  
	solution_cd varchar NOT NULL,
	created_timestamp timestamp DEFAULT now() NULL,
	last_upd_timestamp timestamp DEFAULT now() NULL,
	object_uuid varchar DEFAULT gen_random_uuid() NULL,
	display_seq int4 NULL,
	CONSTRAINT buss_soln_sub_grp_pkey PRIMARY KEY (sub_group_cd),
	CONSTRAINT buss_soln_sub_grp_group_cd_fkey FOREIGN KEY (group_cd) REFERENCES public.buss_soln_group(group_cd)
);

