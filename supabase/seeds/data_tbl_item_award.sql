--
-- PostgreSQL database dump
--

-- \restrict rTYbh0Nmw88URKskiHLDWXCLDbaqvyOmkT1axUX8bb9WuuH6O2s8Dnfy5hsA8Wa

-- Dumped from database version 17.6
-- Dumped by pg_dump version 17.6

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

--
-- Data for Name: data_tbl_item_award; Type: TABLE DATA; Schema: data; Owner: postgres
--

INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload) VALUES
	(1, 2918, 751, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(2, 2918, 752, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(3, 2918, 753, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(4, 2918, 754, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(5, 2918, 755, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(6, 2918, 756, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(7, 2918, 1007, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(8, 2918, 1008, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(9, 2918, 1009, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(10, 2918, 1010, 19, 1, 0, 0, 0, '{"guaranteed": true}'),
	(11, 2918, 1, 29, 99, 0, 0, 0, '{"guaranteed": true}'),
	(12, 2918, 125, 29, 99, 0, 0, 0, '{"guaranteed": true}'),
	(13, 2918, 2038, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(14, 2918, 2037, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(15, 2918, 961, 29, 20, 0, 0, 0, '{"guaranteed": true}'),
	(16, 2918, 1140, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(17, 2918, 325, 29, 5, 0, 0, 0, '{"guaranteed": true}'),
	(18, 2918, 0, 30, 50000, 0, 0, 0, '{"guaranteed": true}'),
	(19, 2918, 1, 30, 500, 0, 0, 0, '{"guaranteed": true}'),
	(20, 2918, 2919, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(21, 2919, 1, 29, 200, 0, 0, 0, '{"guaranteed": true}'),
	(22, 2919, 125, 29, 200, 0, 0, 0, '{"guaranteed": true}'),
	(23, 2919, 962, 29, 20, 0, 0, 0, '{"guaranteed": true}'),
	(24, 2919, 1140, 29, 5, 0, 0, 0, '{"guaranteed": true}'),
	(25, 2919, 128, 29, 20, 0, 0, 0, '{"guaranteed": true}'),
	(26, 2919, 325, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(27, 2919, 326, 29, 2, 0, 0, 0, '{"guaranteed": true}'),
	(28, 2919, 0, 30, 100000, 0, 0, 0, '{"guaranteed": true}'),
	(29, 2919, 1, 30, 500, 0, 0, 0, '{"guaranteed": true}'),
	(30, 2919, 2920, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(31, 2920, 4, 29, 200, 0, 0, 0, '{"guaranteed": true}'),
	(32, 2920, 126, 29, 200, 0, 0, 0, '{"guaranteed": true}'),
	(33, 2920, 964, 29, 30, 0, 0, 0, '{"guaranteed": true}'),
	(34, 2920, 1142, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(35, 2920, 2275, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(36, 2920, 325, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(37, 2920, 324, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(38, 2920, 0, 30, 200000, 0, 0, 0, '{"guaranteed": true}'),
	(39, 2920, 1, 30, 1000, 0, 0, 0, '{"guaranteed": true}'),
	(40, 2920, 2921, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(41, 2921, 113, 29, 300, 0, 0, 0, '{"guaranteed": true}'),
	(42, 2921, 127, 29, 300, 0, 0, 0, '{"guaranteed": true}'),
	(43, 2921, 1586, 29, 20, 0, 0, 0, '{"guaranteed": true}'),
	(44, 2921, 1142, 29, 5, 0, 0, 0, '{"guaranteed": true}'),
	(45, 2921, 3804, 29, 30, 0, 0, 0, '{"guaranteed": true}'),
	(46, 2921, 0, 30, 300000, 0, 0, 0, '{"guaranteed": true}'),
	(47, 2921, 1, 30, 1000, 0, 0, 0, '{"guaranteed": true}'),
	(48, 2921, 2922, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(49, 2922, 113, 29, 500, 0, 0, 0, '{"guaranteed": true}'),
	(50, 2922, 322, 29, 300, 0, 0, 0, '{"guaranteed": true}'),
	(51, 2922, 1587, 29, 20, 0, 0, 0, '{"guaranteed": true}'),
	(52, 2922, 1143, 29, 3, 0, 0, 0, '{"guaranteed": true}'),
	(53, 2922, 3804, 29, 50, 0, 0, 0, '{"guaranteed": true}'),
	(54, 2922, 3805, 29, 10, 0, 0, 0, '{"guaranteed": true}'),
	(55, 2922, 0, 30, 500000, 0, 0, 0, '{"guaranteed": true}'),
	(56, 2922, 1, 30, 2000, 0, 0, 0, '{"guaranteed": true}'),
	(57, 2922, 2923, 29, 1, 0, 0, 0, '{"guaranteed": true}'),
	(58, 2923, 113, 29, 500, 0, 0, 0, '{"guaranteed": true}'),
	(59, 2923, 322, 29, 500, 0, 0, 0, '{"guaranteed": true}'),
	(60, 2923, 1836, 29, 20, 0, 0, 0, '{"guaranteed": true}'),
	(61, 2923, 1143, 29, 5, 0, 0, 0, '{"guaranteed": true}'),
	(62, 2923, 6273, 29, 5, 0, 0, 0, '{"guaranteed": true}'),
	(63, 2923, 0, 30, 1000000, 0, 0, 0, '{"guaranteed": true}'),
	(64, 2923, 1, 30, 3000, 0, 0, 0, '{"guaranteed": true}')
	ON CONFLICT (id) DO NOTHING;


--
-- PostgreSQL database dump complete
--

-- \unrestrict rTYbh0Nmw88URKskiHLDWXCLDbaqvyOmkT1axUX8bb9WuuH6O2s8Dnfy5hsA8Wa

