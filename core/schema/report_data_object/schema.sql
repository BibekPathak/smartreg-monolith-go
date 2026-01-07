CREATE TABLE public.report_data_object_xref (
	report_id int4 NOT NULL,
	data_object_id int4 NOT NULL,
	created_timestamp timestamp DEFAULT now() NULL,
	last_upd_timestamp timestamp DEFAULT now() NULL,
	hidden varchar NULL,
	writeback_enabled varchar DEFAULT 'N'::character varying NULL,
	writeback_tbl_name varchar NULL,
	CONSTRAINT report_data_object_xref_pkey PRIMARY KEY (report_id, data_object_id),
	CONSTRAINT report_data_object_xref_data_object_id_fkey FOREIGN KEY (data_object_id) REFERENCES public.data_object(data_object_id),
	CONSTRAINT report_data_object_xref_report_id_fkey FOREIGN KEY (report_id) REFERENCES public.report(report_id)
);