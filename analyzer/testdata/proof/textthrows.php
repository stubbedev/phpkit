<?php
namespace TextThrows;

final class Text { /** @throws \RuntimeException */ public function __toString(): string { throw new \RuntimeException('x'); } }
final class Fine { public function __toString(): string { return 'a'; } }
function inArray(Text $t): bool { return in_array('a', [$t]); }
function search(Text $t): int|string|false { return array_search('a', [$t]); }
function sorts(Text $t): int { $a = [$t, 'b']; sort($a); return count($a); }
function joins(Text $t): string { return implode(',', [$t]); }
function unique(Text $t): int { return count(array_unique([$t, 'a'])); }
function diff(Text $t): int { return count(array_diff([$t], ['a'])); }
function formats(Text $t): string { return sprintf('%s', $t); }
function vformats(Text $t): string { return vsprintf('%s', [$t]); }
function prints(Text $t): void { printf('%s', $t); }
function replaces(Text $t): string { return str_replace('a', 'b', $t); }
function replacesIn(Text $t): int { return count(str_replace('a', 'b', [$t])); }
function maxes(Text $t): mixed { return max('a', $t); }
function strvals(Text $t): string { return strval($t); }
function settypes(Text $t): string { settype($t, 'string'); return $t; }
function combines(Text $t): int { return count(array_combine([$t], [1])); }
function compares(Text $t): bool { return 'a' < $t; }
function switches(Text $t): int { switch ($t) { case 'a': return 1; default: return 0; } }
function matches(Text $t): int { return match (true) { $t == 'a' => 1, default => 2 }; }
function keys(Text $t): int { return count(array_keys(['a'], $t)); }
function trims(Text $t): string { return trim($t); }
function puts(Text $t): void { file_put_contents('/dev/null', $t); }
function csv(Text $t): void { $h = fopen('php://memory', 'w'); if ($h !== false) { fputcsv($h, [$t], ',', '"', ''); } }
function preg(Text $t): mixed { return preg_replace('/a/', 'b', [$t]); }
function interpolates(Text $t): string { return "a$t"; }
function casts(Text $t): string { return (string) $t; }
function concats(Text $t): string { return 'a' . $t; }
function echoes(Text $t): void { echo $t; }
function printed(Text $t): void { print $t; }
function appends(Text $t): string { $a = 'x'; $a .= $t; return $a; }
function indexes(Text $t): int { $a = ['a' => 1]; return $a[(string) $t]; }
function assigned(Text $t): string { return returnsText($t); }
function returnsText(string $s): string { return $s; }
function inArrayStrict(Text $t): bool { return in_array('a', [$t], true); }
function fineInArray(Fine $t): bool { return in_array('a', [$t]); }
function inObjects(Text $t): bool { return in_array($t, [$t]); }
/** @param list<Text> $l */
function given(array $l): string { return implode(',', $l); }
function caught(Text $t): string { try { return implode(',', [$t]); } catch (\RuntimeException) { return ''; } }
function returned(Text $t): string { return $t; }
function fineReturned(Fine $t): string { return $t; }
final class Holder { public string $text = ''; }
function held(Text $t, Holder $h): void { $h->text = $t; }
function fineHeld(Fine $t, Holder $h): void { $h->text = $t; }
