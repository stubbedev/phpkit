<?php

namespace Sample;

final class Mapped
{
    public function stepped(array $values): void
    {
        ++$values;
    }

    /** @param array{path: string} $resource */
    public function coalesced(array $resource): string
    {
        return $resource['excluded'] ?? $resource['path'];
    }

    /** @param 0|1|2|3 $kind */
    public function chosen(int $kind): string
    {
        return [1 => '', 2 => 'function', 3 => 'const'][$kind];
    }

    public function called(?\Closure $resolver): void
    {
        call_user_func($resolver);
    }

    public function unknown(object $value): void
    {
        $value->later();
    }
}
