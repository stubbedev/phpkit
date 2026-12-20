<?php

namespace ClosureBinding;

class Request
{
    private static ?string $format = null;

    private int $code = 1;
}

final class Stack
{
    public function reset(): void
    {
        $reset = \Closure::bind(static fn () => self::$format = null, null, Request::class);
        $reset();
    }

    public function code(Request $request): int
    {
        return \Closure::bind(fn (): int => $this->code, $request, Request::class)();
    }

    public function read(Request $request): int
    {
        return \Closure::bind(function (): int {
            return $this->code;
        }, $request, Request::class)();
    }
}
