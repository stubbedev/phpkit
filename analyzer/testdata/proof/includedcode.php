<?php

declare(strict_types=1);

namespace App\IncludedCode;

final class Kept
{
    public int $count = 1;

    public function settings(): bool
    {
        $this->count = 2;
        $settings = require __DIR__ . '/includedsettings.php';

        return $this->count === 2 && is_array($settings);
    }
}

function unnamed(): bool
{
    $kept = 1;
    $changed = 1;
    include __DIR__ . '/includedwrites.php';

    return $kept === 1 && $changed === 1;
}

function neverMade(): void
{
    include __DIR__ . '/includedwrites.php';
    echo $never;
}

/** @param array<string, mixed> $values */
function skipped(array $values): bool
{
    $kept = 1;
    extract($values, EXTR_SKIP);

    return $kept === 1;
}

/** @param array<string, mixed> $values */
function prefixed(array $values): bool
{
    $kept = 1;
    extract($values, EXTR_PREFIX_ALL, 'my');

    return $kept === 1;
}

/** @param array<string, mixed> $values */
function existing(array $values): void
{
    extract($values, EXTR_IF_EXISTS);
    echo $never;
}

/** @param array<string, int> $values */
function numbers(array $values): string
{
    $changed = 's';
    extract($values);

    return $changed;
}

function skippedByShape(): int
{
    $kept = 1;
    extract(['kept' => 's', 'made' => 2], EXTR_SKIP);

    return $kept + $made;
}

function prefixedByShape(): int
{
    $kept = 1;
    extract(['kept' => 2, 'made' => 3], EXTR_PREFIX_SAME, 'my');

    return $kept + $my_kept + $made;
}

function existingByShape(): string
{
    $changed = 1;
    extract(['changed' => 's', 'never' => 2], EXTR_IF_EXISTS);

    return $changed . $never;
}

function unknown(string $file, int $given): int
{
    include $file;

    return $given;
}

function untouchedByMethods(): bool
{
    $kept = 1;
    require_once __DIR__ . '/includeddeclares.php';

    return $kept === 1;
}
