<?php

namespace Inspect\BuiltinKeys;

/**
 * @param array<string, array{commands: list<string>}> $commands
 * @param array<string|int, bool> $mixedKeys
 * @param array<string, int> $named
 */
function keys(array $commands, array $mixedKeys, array $named, float $f): array
{
    $sorted = ['b' => 1, 'a' => 2];
    ksort($sorted);
    $shifted = [5 => 'a', 'k' => 'b', 9 => 'c'];
    array_shift($shifted);
    $unshifted = [5 => 'a', 'k' => 'b'];
    array_unshift($unshifted);
    $ordered = [5 => 2, 3 => 1];
    array_multisort($ordered);
    $spliced = [1, 2, 3];
    $removed = array_splice($spliced, 1, 9223372036854775807);
    $taken = $mixedKeys;

    return [
        array_key_first($sorted),
        $shifted,
        $unshifted,
        $ordered,
        $spliced,
        $removed,
        array_splice($taken, 0, 1),
        array_slice([1, 2, 3], 1, 9223372036854775807),
        array_map('strlen', [3 => 'a']),
        array_map(null, [3 => 'a']),
        array_map(static fn (array $c): array => $c['commands'], $commands),
        array_fill_keys([true, false, null, 1.5, '7'], 0),
        array_fill_keys([$f], 0),
        array_pad($named, 5, 0),
        array_change_key_case($named, -1),
        array_change_key_case($named, CASE_LOWER),
    ];
}

function scalars(string $a, string $b, int $n, bool $binary, int $component): array
{
    is_callable($n, true, $name);

    return [
        strcmp($a, $b),
        substr_compare($a, $b, 0),
        strnatcmp($a, $b),
        md5($a),
        md5($a, true),
        sha1($a, $binary),
        intval('ff', 16),
        intval('12', 10),
        mb_chr($n),
        mb_chr(65),
        parse_url($a, $component),
        parse_url($a, PHP_URL_HOST),
        parse_url($a, -1),
        get_class(static fn (): int => 1),
        $name,
    ];
}
