<?php

declare(strict_types=1);

namespace Fixtures\UnknownKeys;

final class Reader
{
    private string $text = 'abc';

    /** @var array<string, int> */
    private array $counts = [];

    /** @param list<string>|false $lines */
    public function lineOfFailable(array|false $lines, mixed $at): string
    {
        return $lines[$at];
    }

    /** @param list<string>|null $lines */
    public function lineOfNullable(?array $lines, mixed $at): string
    {
        return $lines[$at];
    }

    /** @param list<string>|string $lines */
    public function lineOfEither(array|string $lines, mixed $at): string
    {
        return $lines[$at];
    }

    public function character(mixed $at): string
    {
        return $this->text[$at];
    }

    public function hasCharacter(mixed $at): bool
    {
        return isset($this->text[$at]);
    }

    public function replacesCharacter(mixed $at): string
    {
        $this->text[$at] = 'x';

        return $this->text;
    }

    /** @param list<string>|false $lines */
    public function replacesLine(array|false $lines, mixed $at): int
    {
        $lines[$at] = 'x';

        return count($lines);
    }

    public function writesToUnknown(mixed $lines, mixed $at): int
    {
        $lines[$at] = 'x';

        return 1;
    }

    /** @param \ArrayAccess<string, int> $counts */
    public function count(\ArrayAccess $counts, mixed $of): int
    {
        return $counts[$of];
    }

    /** @param \WeakMap<object, int> $counts */
    public function countsObject(\WeakMap $counts, mixed $of): void
    {
        $counts[$of] = 1;
    }

    /** @param list<string>|false $lines */
    public function lineAt(array|false $lines, int $at): string
    {
        return $lines[$at];
    }

    public function characterAt(int $at): string
    {
        return $this->text[$at];
    }

    public function writesAt(mixed $lines, string $at): int
    {
        $lines[$at] = 'x';

        return 1;
    }

    public function appends(mixed $lines): int
    {
        $lines[] = 'x';

        return 1;
    }

    public function countChecked(mixed $of): int
    {
        return is_string($of) ? $this->counts[$of] ?? 0 : 0;
    }

    public function digit(int $number, mixed $at): int
    {
        return $number[$at];
    }

    public function nothing(mixed $at): mixed
    {
        $none = null;

        return $none[$at];
    }

    public function property(\stdClass $of, mixed $at): mixed
    {
        return $of[$at];
    }
}
