CREATE TABLE public.report_linked_xref (
	report_id int4 NOT NULL,
	linked_report_id int4 NOT NULL,
	created_timestamp timestamp DEFAULT now() NULL,
	last_upd_timestamp timestamp DEFAULT now() NULL,
	report_order int4 NULL,
	link_report_job_run_option varchar DEFAULT 'LATEST_RUN'::character varying NULL,
	CONSTRAINT report_linked_xref_pkey PRIMARY KEY (report_id, linked_report_id),
	CONSTRAINT report_linked_xref_linked_report_id_fkey FOREIGN KEY (linked_report_id) REFERENCES public.report(report_id),
	CONSTRAINT report_linked_xref_report_id_fkey FOREIGN KEY (report_id) REFERENCES public.report(report_id)
);