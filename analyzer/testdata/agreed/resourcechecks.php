<?php
namespace Agreed\Resourcechecks;
/** @param string $r
 * @param resource $q
 * @param resource|null $n
 * @param int|resource $i
 * @param mixed $m */
function q1($r, $q, $n, $i, $m, string $s, \CurlHandle $c, array $arr, ?int $z): void {
 if (is_resource($r)) { echo 1; } if (is_resource($q)) { echo 1; } if (is_resource($n)) { echo 1; } if (is_resource($i)) { echo 1; }
 if (is_resource($m)) { echo 1; } if (is_resource($s)) { echo 1; } if (is_resource($c)) { echo 1; } if (is_resource($arr)) { echo 1; } if (is_resource($z)) { echo 1; }
 fclose($q); if (is_resource($q)) { echo 1; } if (!is_resource($n)) { return; } if (is_resource($n)) { echo 1; }
 $h = fopen('a', 'r'); if (is_resource($h)) { echo 1; } if ($h !== false && is_resource($h)) { echo 1; }
}
/** @return false */ function no(): bool { return false; }
/** @return ($v is int ? bool : false) */ function maybe(mixed $v): bool { return $v === 5; }
function a(string $s, int $i): void { if (no()) { echo 1; } if (maybe($s)) { echo 1; } if (maybe($i)) { echo 1; } if (!maybe($s)) { echo 1; } if (maybe($s) && $i > 1) { echo 1; } $b = maybe($s); if ($b) { echo 1; } echo maybe($s) ? 1 : 2; while (maybe($s)) { echo 1; } if (\is_resource($s)) { echo 1; } if (!is_resource($s)) { throw new \Exception; } assert(is_resource($s)); }
/** @param resource $s */ function b($s): void { if (!is_resource($s)) { throw new \Exception; } if (is_resource($s)) { echo 1; } }
/** @param string $s */ function c($s): void { if (!is_resource($s)) { throw new \Exception; } echo 1; }
