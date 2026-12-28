<?php

declare(strict_types=1);

namespace App\IncludedCode;

final class Counter
{
    public int $count = 1;
}

function writtenByFile(): bool
{
    $changed = 1;
    include __DIR__ . '/includedwrites.php';

    return $changed === 1;
}

function madeByFile(): string
{
    include __DIR__ . '/includedwrites.php';

    return is_string($made) ? $made : '';
}

function writtenByFileOfFile(): bool
{
    $changed = 1;
    require __DIR__ . '/includedchained.php';

    return $changed === 1;
}

function perhapsMadeBefore(bool $before): string
{
    if ($before) {
        $made = 'before';
    }
    include __DIR__ . '/includedwrites.php';

    return is_string($made) ? $made : '';
}

function objectWrittenByFile(): bool
{
    $counter = new Counter();
    $counter->count = 2;
    include __DIR__ . '/includedcounts.php';

    return $counter->count === 2;
}

function writtenByUnknownFile(string $file): string
{
    $changed = 1;
    $counter = new Counter();
    $counter->count = 2;
    include $file;
    if ($changed === 1 || $counter->count === 2) {
        return 'kept';
    }
    if (isset($changed)) {
        return 'set';
    }

    return is_string($made) ? $made : 'unset';
}

function writtenOnOnePath(bool $include, string $file): string
{
    if ($include) {
        include $file;
    }

    return isset($made) ? 'made' : 'missing';
}

function writtenByEvaluatedCode(string $code): bool
{
    $changed = 1;
    eval($code);

    return $changed === 1;
}

/** @param array<string, mixed> $values */
function writtenByExtract(array $values): bool
{
    $changed = 1;
    extract($values);

    return $changed === 1 || $made === 2;
}

/** @param array<string, mixed> $values */
function writtenByFlags(array $values, bool $skips): bool
{
    $changed = 1;
    extract($values, $skips ? EXTR_SKIP : EXTR_OVERWRITE);

    return $changed === 1;
}

/** @param array<string, mixed> $values */
function writtenWithPrefix(array $values): bool
{
    $my_changed = 1;
    extract($values, EXTR_PREFIX_ALL, 'my');

    return $my_changed === 1;
}

function writtenByShape(bool $longer): bool
{
    $changed = 1;
    $values = ['made' => 2];
    if ($longer) {
        $values['changed'] = 's';
    }
    extract($values);

    return $changed === 1;
}

function writtenByName(string $name): bool
{
    $changed = 1;
    $$name = 2;

    return $changed === 1;
}

function itemWrittenByName(string $name): bool
{
    $changed = [1];
    $$name['more'] = 2;

    return $changed === [1];
}

function steppedByName(string $name): bool
{
    $changed = 1;
    $$name++;

    return $changed === 1;
}

function unsetByName(string $name): bool
{
    $changed = 1;
    unset($$name);

    return isset($changed);
}

function listedAfterwards(string $file): bool
{
    $changed = 1;
    include $file;

    return get_defined_vars()['changed'] === 1 || compact('changed')['changed'] === 1;
}

final class Including
{
    private int $state = 1;

    public function written(string $file): bool
    {
        $this->state = 2;
        include $file;

        return $this->state === 2;
    }
}
