<?php
namespace Agreed\Mixedmatches;
/** @param mixed $l */ function documented($l): string { return match ($l) { null => 'X', true => '1', false => '0', }; }
/** @param array<mixed> $o */ function offset(array $o): string { return match ($o['x']) { 'a' => 'X', 'b' => '1', }; }
/** @param mixed $o */ function ruled($o): string { return match (true) { $o === 1 => 'X', is_string($o) => 'z' }; }
function covered(mixed $o): string { return match ($o) { 'a' => 'X', default => 'y' }; }
function narrowed(mixed $o): string { if ($o !== 1 && $o !== 2) { return ''; } return match ($o) { 1 => 'X', 2 => 'y' }; }
function decoded(string $s): string { return match (json_decode($s)) { 1 => 'a' }; }
/** @template T
 * @param T $t */ function bounded($t): string { return match ($t) { 1 => 'a' }; }
