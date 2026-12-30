<?php

declare(strict_types=1);

namespace App;

use App\Shapes\kind;

final class Expressions
{
    private final function sealed(): void {}

    /** @param list<string> $list */
    public function values(array $list, ?self $next, string $text = null, int|string $number = null): int
    {
        $this->sealed();
        $this->Sealed();
        $first = array_values($list);
        $text ??= '';
        $second = (string) $text . (int)-1;
        $third = array_values($list ?: $first);
        $used = 1;
        $given = 2;
        $both = function () use ($used, $given): int { return $given; };
        $none = function () use ($used): int { return 1; };
        $name = $next?->first;
        $name = $name ?? null;

        unused:
        return count($first) + strlen($second) + count($third) + $both() + $none() + strlen((string) $name);
    }

    public ?string $first = null;

    #[\Override]
    public function first(): void {}

    #[\Deprecated, \Override]
    public function last(): void {}

    public function loop(Shapes\Kind $kind): ?string
    {
        return $kind?->name() ?? null;
    }
}

final class Marked extends \ArrayObject
{
    public function count(): int
    {
        return 0;
    }
}

function calls(): void
{
    (void) strlen('a');
    \Closure::bind(static fn (): int => 1, new Marked());
}

/** @param-closure-this Marked $f */
function bound(\Closure $f): void
{
    $f();
}

bound(static fn (): int => 1);
