<?php

namespace SharedProperties;

class Node
{
}

class Leaf extends Node
{
    public string $name = '';
}

/** @template T of Node */
class Holder
{
    /** @var T */
    public Node $node;

    /** @param T $node */
    public function __construct(Node $node)
    {
        $this->node = $node;
    }
}

/** @extends Holder<Leaf> */
class LeafHolder extends Holder
{
}

/**
 * @template T of Node
 * @param Holder<T>&LeafHolder $holder
 */
function named(Holder $holder): string
{
    return $holder->node->name;
}
