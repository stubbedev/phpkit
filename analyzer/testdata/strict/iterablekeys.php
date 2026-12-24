<?php

namespace Strict\Iterablekeys;

/** @param iterable<array-key, string> $rows */
function keyed(iterable $rows): void
{
}

/** @param iterable<string> $rows */
function unkeyed(iterable $rows): void
{
}

/**
 * @param iterable<string> $values
 * @param iterable<int, string> $numbered
 */
function sends(iterable $values, iterable $numbered): void
{
    keyed($values);
    keyed($numbered);
    unkeyed($values);
    unkeyed($numbered);
}
