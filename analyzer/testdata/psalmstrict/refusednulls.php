<?php

declare(strict_types=1);

class Node
{
    public function next(): ?Node
    {
        return null;
    }

    public static function make(Node $node): void
    {
        echo $node::class;
    }

    public static function makeLate(Node $node): self
    {
        $found = $node->next();
        static::make($found);

        return $found;
    }

    public function open(Node $node): void
    {
        echo $node::class;
    }

    final public function closed(Node $node): void
    {
        echo $node::class;
    }
}

class Typed
{
    public function __construct(public Node $node)
    {
    }

    /** @param class-string<Typed> $class */
    public static function dynamic(string $class, Node $node): Node
    {
        $found = $node->next();
        new $class($found);

        return $found;
    }

    public static function late(Node $node): Node
    {
        $found = $node->next();
        new static($found);

        return $found;
    }
}

class Documented
{
    /** @param Node $node */
    public function __construct(public $node)
    {
    }
}

function takes(Node $node, int $rest = 0): void
{
    echo $node::class, $rest;
}

function takesNull(Node $node = null): void
{
    echo $node === null;
}

function replaces(Node &$node): void
{
    $node = new Node();
}

function constructed(Node $node): Node
{
    $found = $node->next();
    new Typed($found);

    return $found;
}

function called(Node $node): Node
{
    $found = $node->next();
    takes($found);

    return $found;
}

function calledByName(Node $node): Node
{
    $found = $node->next();
    takes(rest: 1, node: $found);

    return $found;
}

function calledStatically(Node $node): Node
{
    $found = $node->next();
    Node::make($found);

    return $found;
}

function calledFinal(Node $node): Node
{
    $found = $node->next();
    $node->closed($found);

    return $found;
}

function calledOverridable(Node $node): Node
{
    $found = $node->next();
    $node->open($found);

    return $found;
}

function documented(Node $node): Node
{
    $found = $node->next();
    new Documented($found);

    return $found;
}

function acceptedNull(Node $node): Node
{
    $found = $node->next();
    takesNull($found);

    return $found;
}

function reassigned(Node $node): Node
{
    $found = $node->next();
    takes($found, ($found = $node->next()) === null ? 1 : 2);

    return $found;
}
