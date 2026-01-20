CREATE TABLE IF NOT EXISTS public.subscriptions
(
    user_id character varying COLLATE pg_catalog."default" NOT NULL,
    service_name character varying COLLATE pg_catalog."default" NOT NULL,
    price integer NOT NULL DEFAULT 0,
    start_date date NOT NULL,
    end_date date,
    CONSTRAINT subscriptions_pkey PRIMARY KEY (user_id, service_name)
);

ALTER TABLE IF EXISTS public.subscriptions
    OWNER to admin;