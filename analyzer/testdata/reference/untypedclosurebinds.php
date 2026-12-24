<?php
namespace Untypedclosurebinds;

interface Node {}

/** @template T */
final class Differ
{
    /** @param callable(T, T): bool $isEqual */
    public function __construct(private $isEqual) {}
}

final class Printer
{
    /** @var Differ<Node> */
    private Differ $untyped;

    /** @var Differ<Node> */
    private Differ $typed;

    public function init(): void
    {
        $this->untyped = new Differ(function ($a, $b) {
            return $a === $b;
        });
        $this->typed = new Differ(function (Node $a, Node $b): bool {
            return $a === $b;
        });
    }
}
