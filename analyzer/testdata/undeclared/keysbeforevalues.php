<?php
namespace KeysBeforeValues;
/** @param array<string, int> $counts */
function counted(array $counts, string $name): string { $counts[$key = $name] = ($counts[$key] ?? 0) + 1; return $key; }
/** @param array<string, string> $texts */
function filled(array $texts, string $name): array { $texts[$key = 'k' . $name] ??= $key; return $texts; }
/** @param array<string, string> $texts */
function joined(array $texts, string $name): array { $texts[$key = $name . '!'] = $key; $texts[$key] .= $key; return $texts; }
function nested(string $name): array { $all = []; $all[$outer = 'k' . $name][$inner = $outer . '.'] = $outer . $inner; return $all; }
function lateInner(string $name): array { $all = []; $all[$key][$key = $name] = 1; return $all; }
function lateKey(string $name): array { $all = ['a' => 'x']; $all[$key] .= $key = $name; return $all; }
function calledFirst(string $name): array { $all = []; $all[strtoupper($key = 'k' . $name)] = $key; return $all; }
function named(object $of, string $name): object { $of->{$property = $name} = $property; return $of; }
function byName(): string { ${$name = 'made'} = $name; return $name; }
function referred(string $name): array { $all = []; $all[$key = 'k' . $name] = &$key; return $all; }
function writtenSince(string $name): array { $all = []; $all[($key = $name) . '.'] = $key = 5; return [$all, $key]; }
function asked(): array { $all = []; $all[$key ?? 'none'] = $key = 'late'; return $all; }
function listed(string $name): array { [$all[$key = 'k' . $name], $all[$key . '.']] = [1, 2]; return $all; }
function listedLate(string $name): array { [$all[$key = $name]] = [$key]; return $all; }
function valueBeforeKey(): array { foreach (['a' => 1] as $all[$at] => $at) { } return $all; }
function keyLast(): string { foreach (['a' => 1] as $same => $same) { } return $same; }
echo json_encode([counted([], 'a'), filled([], 'a'), joined([], 'a'), nested('a'), lateInner('a'), lateKey('a'), calledFirst('a'), named(new \stdClass(), 'a'), byName(), referred('a'), writtenSince('a'), asked(), listed('a'), listedLate('a'), valueBeforeKey(), keyLast()]), "\n";
