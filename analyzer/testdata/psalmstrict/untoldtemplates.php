<?php

namespace PsalmStrict\UntoldTemplates;

/** @template TInput of string|int|null */
final class Input
{
    /** @param array<string, mixed> $values */
    public function __construct(public array $values = [])
    {
    }
}

/** @template TInput of string|int|null */
final class Told
{
    /** @param array<TInput> $values */
    public function __construct(public array $values = [])
    {
    }
}

/** @template TInput */
final class Unbounded
{
}

final class Request
{
    /** @var Input<string> */
    public Input $query;

    /** @var Told<string> */
    public Told $told;

    /** @var Unbounded<string> */
    public Unbounded $unbounded;

    /** @var \SplObjectStorage<Request, null> */
    public \SplObjectStorage $seen;

    /** @param array<string, mixed> $query */
    public function __construct(array $query)
    {
        $this->query = new Input($query);
        $this->told = new Told();
        $this->unbounded = new Unbounded();
        $this->seen = new \SplObjectStorage();
    }

    /** @return Input<string> */
    public static function input(): Input
    {
        return new Input();
    }

    /** @return Input<string|int|null> */
    public static function any(): Input
    {
        return new Input();
    }
}
