<?php
namespace CountedIndexes;
/** @param list<string> $xs */
function advanced(array $xs): void { $n = count($xs); $i = 0; while ($i < $n) { echo $xs[$i++]; } }
/** @param list<string> $xs */
function paired(array $xs): void { foreach ($xs as $k => $x) { if ($k > 0) { echo $xs[$k - 1]; } echo $xs[$k], $x; } }
/** @param list<string> $xs */
function taken(array $xs): void { $n = count($xs); for ($i = 0; $i < $n; $i++) { $at = $i; echo $xs[$at]; } }
/** @param list<string> $xs */
function reversed(array $xs): void { for ($i = count($xs); $i-- > 0;) { echo $xs[$i]; } }
/** @param non-empty-list<string> $xs */
function last(array $xs): string { return $xs[count($xs) - 1]; }

/** @param list<string> $xs */
function beyond(array $xs): void { $n = count($xs); $i = 0; while ($i < $n) { echo $xs[++$i]; } }
/** @param list<string> $xs */
function twice(array $xs): void { $n = count($xs); $i = 0; while ($i < $n) { echo $xs[$i++], $xs[$i++]; } }
/** @param list<string> $xs */
function following(array $xs): void { foreach ($xs as $k => $x) { echo $xs[$k + 1], $x; } }
/** @param list<string> $xs */
function shortened(array $xs): void { foreach ($xs as $k => $x) { if ($k > 0) { echo $xs[$k - 1]; } $xs = array_slice($xs, 2); echo $x; } }
/** @param list<string> $xs */
function popped(array $xs): void { foreach ($xs as $k => $x) { array_pop($xs); echo $xs[$k], $x; } }
/** @param array<int, string> $xs */
function gaps(array $xs): void { foreach ($xs as $k => $x) { if ($k > 0) { echo $xs[$k - 1]; } echo $x; } }
/** @param list<string> $xs
 * @param list<string> $ys */
function others(array $xs, array $ys): void { foreach ($xs as $k => $x) { echo $ys[$k], $x; } }
/** @param list<string> $xs */
function back(array $xs): void { $i = count($xs); while ($i > 0) { echo $xs[$i--]; } }
foreach (['advanced', 'paired', 'taken', 'reversed', 'last', 'beyond', 'twice', 'following', 'shortened', 'popped', 'back'] as $f) {
    echo $f, ' ';
    (__NAMESPACE__ . "\\$f")(['a', 'b', 'c']);
    echo "\n";
}
