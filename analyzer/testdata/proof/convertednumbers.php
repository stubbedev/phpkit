<?php
namespace ConvertedNumbers;
/**
 * @param list<float> $ratios
 * @return list<string>
 */
function replaced(array $ratios): array { return preg_replace('/a/', 'b', $ratios) ?? []; }
function printed(float $ratio): string { return sprintf('%s', $ratio); }
function shortened(float $ratio): string { return sprintf('%5.1f and %d', $ratio, $ratio); }
/** @param array{int, float} $row */
function listed(array $row): string { return vsprintf('%s %s', $row); }
function filtered(float $ratio): mixed { return filter_var($ratio, FILTER_DEFAULT); }
function sent(float $ratio): string { return http_build_query(['a' => ['b' => $ratio]]); }
function saved(float $ratio): int|false { return file_put_contents('php://memory', [$ratio]); }
function settled(float $ratio): mixed { $kept = $ratio; settype($kept, 'string'); return $kept; }
function settledShort(float $ratio): mixed { $kept = $ratio; settype($kept, 'int'); return $kept; }
/** @param array{int, float} $row */
function known(float $ratio, array $row): string
{
    return sprintf('%s', 1.5) . sprintf('%s %f', 1, $ratio) . sprintf('%d', 5) . vsprintf('%s %.2f', $row) . http_build_query(['a' => 1.5]) . implode(',', preg_replace('/a/', 'b', [2.5]) ?? []);
}
function bounded(float $ratio): string { return $ratio > 0.0 && $ratio < 9.0 ? sprintf('%s %d', $ratio, $ratio) : ''; }
function read(float $ratio): int { return intval($ratio); }
function readKnown(string $text): int { return intval(1.5) + intval('1e30') + intval($text); }
