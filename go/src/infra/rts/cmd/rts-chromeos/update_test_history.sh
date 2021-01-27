#! /bin/bash
set -x

f1-sql --input_file test_history.sql \
       --csv_output \
       --output_file test_history.csv \
       --noprint_queries \
       --nocsv_print_column_names