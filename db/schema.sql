--
-- PostgreSQL database dump
--

\restrict hmO7c2sPKjrgyQPywtX4oyQO0sjrKQoFmzNPrRKs2WrTB6A6oRFgyegVUeIrGmd

-- Dumped from database version 18.7 (70668ff2)
-- Dumped by pg_dump version 18.7

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: JobStatus; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."JobStatus" AS ENUM (
    'PENDING',
    'PROCESSING',
    'COMPLETED',
    'FAILED'
);


--
-- Name: JobType; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public."JobType" AS ENUM (
    'IMAGE_PROCESSING',
    'VIDEO_PROCESSING',
    'EMAIL'
);


--
-- Name: File; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public."File" (
    id text NOT NULL,
    name text DEFAULT 'unknown'::text NOT NULL,
    key text NOT NULL,
    "contentType" text DEFAULT 'application/octet-stream'::text NOT NULL,
    "contentLength" integer DEFAULT 0 NOT NULL,
    "isPublic" boolean DEFAULT true NOT NULL,
    ready boolean DEFAULT false NOT NULL,
    deleted boolean DEFAULT false NOT NULL,
    "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    "updatedAt" timestamp(3) without time zone NOT NULL
);


--
-- Name: Job; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public."Job" (
    id integer NOT NULL,
    type public."JobType" NOT NULL,
    status public."JobStatus" DEFAULT 'PENDING'::public."JobStatus" NOT NULL,
    payload jsonb NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    "maxAttempts" integer DEFAULT 3 NOT NULL,
    error text,
    "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    "updatedAt" timestamp(3) without time zone NOT NULL,
    "startedAt" timestamp(3) without time zone,
    "nextRetryAt" timestamp(3) without time zone,
    "completedAt" timestamp(3) without time zone,
    "lockedAt" timestamp(3) without time zone,
    "heartbeatAt" timestamp(3) without time zone
);


--
-- Name: Job_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public."Job_id_seq"
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: Job_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public."Job_id_seq" OWNED BY public."Job".id;


--
-- Name: Job id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public."Job" ALTER COLUMN id SET DEFAULT nextval('public."Job_id_seq"'::regclass);


--
-- Name: File File_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public."File"
    ADD CONSTRAINT "File_pkey" PRIMARY KEY (id);


--
-- Name: Job Job_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public."Job"
    ADD CONSTRAINT "Job_pkey" PRIMARY KEY (id);


--
-- Name: File_key_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX "File_key_key" ON public."File" USING btree (key);


--
-- Name: Job_type_status_attempts_createdAt_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX "Job_type_status_attempts_createdAt_idx" ON public."Job" USING btree (type, status, attempts, "createdAt");


--
-- Name: Job_type_status_heartbeatAt_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX "Job_type_status_heartbeatAt_idx" ON public."Job" USING btree (type, status, "heartbeatAt");


--
-- Name: Job_type_status_nextRetryAt_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX "Job_type_status_nextRetryAt_idx" ON public."Job" USING btree (type, status, "nextRetryAt");


--
-- PostgreSQL database dump complete
--

\unrestrict hmO7c2sPKjrgyQPywtX4oyQO0sjrKQoFmzNPrRKs2WrTB6A6oRFgyegVUeIrGmd

