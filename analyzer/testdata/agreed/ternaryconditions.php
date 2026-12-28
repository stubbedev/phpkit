<?php
namespace Agreed\Ternaryconditions;
function either(mixed $value, ?int $n, bool $b, int|string $x): void {
    if (is_array($value) ? !is_string(array_key_first($value)) : $value instanceof \Traversable) {
        \Agreed\shown($value);
        foreach ($value as $item) { echo 1; }
    } else {
        foreach ($value as $item) { echo 1; }
    }
    if ($b ? $n !== null : is_int($n)) { \Agreed\shown($n); }
    if ($b ? $n !== null : is_string($x)) { \Agreed\shown($n); \Agreed\shown($x); }
    if (!($b ? is_int($x) : is_int($x))) { \Agreed\shown($x); }
    if ($n !== null ? false : is_int($x)) { \Agreed\shown($n); \Agreed\shown($x); }
    if ($n ?: is_int($x)) { \Agreed\shown($n); \Agreed\shown($x); }
}
function filled(mixed $m, string $host): void {
    if (!$m) { return; }
    if ('{' !== $m[0] ? $m !== $host : !is_int($m)) { return; }
    \Agreed\shown($m);
}
/** @param mixed $m */
function compared($m, string $host): void {
    if ($m && $m === $host) { \Agreed\shown($m); }
    if ($m === $host) { \Agreed\shown($m); }
}
