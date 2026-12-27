<?php
namespace Agreed\ConditionalParams;

/**
 * @param list<list<string>>|null $rows
 * @phpstan-param ($rows is null ? list<list<string>> : list<string|list<string>>) $headers
 */
function f(array $headers = [], ?array $rows = null): void
{
    \Agreed\shown($headers);
    if ($rows === null) {
        \Agreed\shown($headers);
        $rows = $headers;
        \Agreed\shown($rows);
        $headers = [];
        \Agreed\shown($rows);
    } else {
        \Agreed\shown($headers);
    }
    \Agreed\shown($headers);
    \Agreed\shown($rows);
}

/** @param ($b is true ? string : int) $v */
function g(bool $b, $v): void
{
    \Agreed\shown($v);
    if ($b) { \Agreed\shown($v); } else { \Agreed\shown($v); }
    $b = false;
    \Agreed\shown($v);
}

/** @param ($b is not null ? string : int) $v */
function h(?string $b, $v): void
{
    if ($b) { \Agreed\shown($v); return; }
    \Agreed\shown($v);
    if ($b === null) { \Agreed\shown($v); }
    $c = $v;
    \Agreed\shown($c);
}
