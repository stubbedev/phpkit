<?php

namespace App\NamedFilters;

function unused(string $text): void
{
    filter_var($text, filter: FILTER_VALIDATE_INT);
    filter_var(options: ['options' => ['min_range' => 1]], filter: FILTER_VALIDATE_INT, value: $text);
    filter_var($text, options: FILTER_NULL_ON_FAILURE);
    filter_input(type: INPUT_GET, filter: FILTER_VALIDATE_INT, var_name: 'a');
}

function throwing(string $text): void
{
    filter_var($text, filter: FILTER_VALIDATE_INT, options: ['flags' => FILTER_THROW_ON_FAILURE]);
    filter_var($text, options: FILTER_THROW_ON_FAILURE, filter: FILTER_VALIDATE_INT);
    filter_var($text, FILTER_VALIDATE_INT, FILTER_THROW_ON_FAILURE);
}
