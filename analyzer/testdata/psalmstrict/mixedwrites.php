<?php

namespace App\MixedWrites;

final class Holder
{
    public mixed $value = null;

    public ?Holder $next = null;

    public function twice(self $other): void
    {
        $other->value->first = 1;
        $other->value->second();
        $other->value->third();
        echo $other->value->first + 1;
    }

    public function read(mixed $value): int
    {
        $value->count = 1;

        return $value->count;
    }

    public function text(mixed $value): string
    {
        $value->name = 'a';
        if ($value->name === 'b') {
            return 'never';
        }

        return $value->name;
    }

    public function typed(self $other): int
    {
        $other->value = 1;

        return $other->value;
    }

    public function open(object $value): int
    {
        $value->count = 1;

        return $value->count;
    }

    public function known(\stdClass $value): int
    {
        $value->count = 1;

        return $value->count;
    }

    /** @param \stdClass|mixed $value */
    public function nested($value): void
    {
        $value->next->count = 1;
        echo $value->next->count;
    }

    public function tested(mixed $value): int
    {
        if ($value instanceof \stdClass) {
            $value->count = 1;

            return $value->count;
        }

        return 0;
    }

    public function tried(mixed $value): int
    {
        if (is_int($value->count)) {
            return $value->count;
        }

        return 0;
    }

    public function rewritten(mixed $value): int
    {
        if (is_int($value->count)) {
            $value->count = 'a';

            return $value->count;
        }

        return 0;
    }

    public function aliased(mixed $value): int
    {
        $same = $value;
        if (is_int($same->count)) {
            $value->count = 'a';

            return $same->count;
        }

        return 0;
    }
}
