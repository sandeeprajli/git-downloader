create schema if not exists public;
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE public.gif
(
    gif_id     uuid                     default public.gen_random_uuid() not null,
    name       varchar(255)                                              not null,
    url        varchar(255)                                              not null,
    rank       integer                                                   not null,
    created_at timestamp with time zone DEFAULT now()                    NOT NULL,
    updated_at timestamp with time zone DEFAULT now()                    NOT NULL,
    deleted_at timestamp with time zone DEFAULT null,
    expires_at timestamp with time zone DEFAULT null,
    primary key (gif_id)
);

CREATE INDEX gif_name on public.gif (name);