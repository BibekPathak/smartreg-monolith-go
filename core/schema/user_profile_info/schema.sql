CREATE TABLE public.user_profile_info (
	user_id int4 NOT NULL,
	profile_info_type_cd varchar NOT NULL,
	user_profile_info_value varchar NULL,
	created_timestamp timestamp DEFAULT now() NULL,
	last_upd_timestamp timestamp DEFAULT now() NULL,
	CONSTRAINT user_profile_info_pkey PRIMARY KEY (user_id, profile_info_type_cd),
	CONSTRAINT user_profile_info_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.user_master(user_id)
);