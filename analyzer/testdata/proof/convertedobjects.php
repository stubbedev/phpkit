<?php

declare(strict_types=1);

namespace ConvertedObjects;

final class Plain {}
final class Text { public function __toString(): string { return '1'; } }
enum Suit: int { case A = 1; }

function castsInt(Plain $o): int { return (int) $o; }
function castsFloat(Plain $o): float { return (float) $o; }
function castsIntval(Plain $o): int { return intval($o); }
function castsFloatval(Plain $o): float { return floatval($o); }
function castsGmp(\GMP $o): int { return (int) $o; }
function castsCurl(\CurlHandle $o): int { return (int) $o; }
function castsCurlFloat(\CurlHandle $o): float { return (float) $o; }
/** @param array<int, int> $o */
function castsArray(array $o): string { return (string) $o; }
function settlesInt(object $o): mixed { settype($o, 'integer'); return $o; }
function settlesInt2(Plain $o): mixed { settype($o, 'int'); return $o; }
function settlesFloat(Plain $o): mixed { settype($o, 'float'); return $o; }
function settlesDouble(Text $o): mixed { settype($o, 'double'); return $o; }
function settlesBool(Plain $o): mixed { settype($o, 'bool'); return $o; }
function settlesArrayType(Plain $o): mixed { settype($o, 'array'); return $o; }
function settlesNull(Plain $o): mixed { settype($o, 'null'); return $o; }
function settlesText(Text $o): mixed { settype($o, 'string'); return $o; }
function settlesPlainText(Plain $o): mixed { settype($o, 'string'); return $o; }
/** @param array<int, int> $o */
function settlesArray(array $o): mixed { settype($o, 'string'); return $o; }
/** @param array<int, int> $o */
function settlesArrayInt(array $o): mixed { settype($o, 'int'); return $o; }
function settlesNumber(\GMP $o): mixed { settype($o, 'int'); return $o; }
function settlesUnknown(Plain $o, string $to): mixed { settype($o, $to); return $o; }
function settlesMixed(mixed $o): mixed { settype($o, 'int'); return $o; }
function settlesMixedText(mixed $o): mixed { settype($o, 'string'); return $o; }
function settlesUnion(Plain|int $o): mixed { settype($o, 'int'); return $o; }
/** @param resource $o */
function settlesHandle($o): mixed { settype($o, 'int'); return $o; }
function settlesString(string $o): mixed { settype($o, 'int'); return $o; }

function switches(object $o): int { switch ($o) { case 1: return 1; } return 0; }
function switchesPlain(Plain $o): int { switch ($o) { case 1: return 1; default: return 2; } }
function switchesFloat(Plain $o): int { switch ($o) { case 1.5: return 1; default: return 2; } }
function switchesText(Text $o): int { switch ($o) { case '1': return 1; default: return 2; } }
function switchesString(Plain $o): int { switch ($o) { case 'a': return 1; default: return 2; } }
function switchesBool(Plain $o): int { switch ($o) { case true: return 1; default: return 2; } }
function switchesNull(?Plain $o): int { switch ($o) { case null: return 1; default: return 2; } }
function switchesEnum(Suit $o): int { switch ($o) { case Suit::A: return 1; default: return 2; } }
function switchesObjects(Plain $o, Plain $p): int { switch ($o) { case $p: return 1; default: return 2; } }
function switchesMixed(mixed $o): int { switch ($o) { case 1: return 1; default: return 2; } }
function switchesInt(int $o, Plain $p): int { switch ($o) { case $p: return 1; default: return 2; } }
function switchesTrue(int $o, Plain $p): int { switch (true) { case $o > 1: return 1; default: return 2; } }
function switchesLater(Plain $o): int { switch ($o) { case true: return 1; case 2: return 1; default: return 2; } }
function switchesNumber(int $o): int { switch ($o) { case 1: return 1; default: return 2; } }
