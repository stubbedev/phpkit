<?php
namespace Agreed\Assignedcounts;
/** @param array{string, string}|array{string, string, string}|array{0: string, 1?: int} $m */
function sized(array $m): void {
    if (2 === $count = count($m)) { \Agreed\shown($m); \Agreed\shown($count); }
    if (3 === $count) { \Agreed\shown($m); }
    if (($n = count($m)) > 2) { \Agreed\shown($m); \Agreed\shown($n); }
    if (($n = count($m)) !== 3) { \Agreed\shown($m); \Agreed\shown($n); }
    if (3 === $n = \count($m)) { echo $m[2]; } else { echo $m[2]; }
}
/** @param list<string> $l */
function listed(array $l): void {
    if (($n = count($l)) > 0) { \Agreed\shown($l); \Agreed\shown($n); }
    \Agreed\shown($n);
}
