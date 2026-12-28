<?php
namespace Psalmstrict\Intersectedcallables;

/** @template THandler */
final class Stack
{
    /** @var (callable&THandler)|null */
    private $handler;

    /** @param (callable&THandler)|null $handler */
    public function __construct(?callable $handler = null)
    {
        $this->handler = $handler;
    }

    /** @return (callable&THandler)|null */
    public function handler(): ?callable
    {
        return $this->handler;
    }

    /** @return self<callable(int): string> */
    public static function make(): self
    {
        $stack = new self(static fn(int $n): string => \str_repeat('a', $n));

        return $stack;
    }
}
