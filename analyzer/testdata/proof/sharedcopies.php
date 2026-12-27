<?php

namespace SharedCopies;

/** @return array{bool, bool} */
function writtenInCopy(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $x = $b + [1];
    $q = &$x['k'];
    $q = 5;

    return [$r === 1, $later() === []];
}

/** @return array{bool, bool} */
function steppedInResult(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $x = array_map(fn (int $number): array => $b + [$number], [1]);
    $q = &$x[0]['k'];
    $q++;

    return [$r === 1, $later() === []];
}

/** @return array{bool, bool} */
function writtenByCallback(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $made = array_map(function (int $number) use ($b): int {
        $copy = $b;
        $copy['k'] = 5;
        return $number;
    }, [1]);

    return [$r === 1, $made === $later()];
}

/** @return array{bool, bool} */
function onlyRead(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $made = array_map(fn (int $number): array => $b + [$number], [1]);

    return [$r === 1, $made === $later()];
}

/** @return array{int, bool, bool, bool} */
function readAtOnce(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $x = $b + [1];
    $q = &$x['k'];

    return [$q = 5, $b['k'] === 1, $b === ['k' => 1], $later() === []];
}

/** @return array{int, bool, bool} */
function steppedAtOnce(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $x = $b + [1];
    $q = &$x['k'];

    return [++$q, $b['k'] === 1, $later() === []];
}

echo json_encode([writtenInCopy(), steppedInResult(), writtenByCallback(), onlyRead(), readAtOnce(), steppedAtOnce()]), "\n";
