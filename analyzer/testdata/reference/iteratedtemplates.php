<?php

namespace IteratedTemplates;

class Node
{
}

/**
 * @template T as array<Node>
 * @param T $nodes
 */
function byValue(array $nodes): void
{
    foreach ($nodes as $k => $node) {
        echo get_class($node);
    }
}

/**
 * @template T as array<Node>
 * @param T $nodes
 */
function byRef(array $nodes): void
{
    foreach ($nodes as &$node) {
        echo get_class($node);
    }
}

/** @param array<Node> $nodes */
function plainRef(array $nodes): void
{
    foreach ($nodes as &$node) {
        echo get_class($node);
    }
}

/**
 * @template T as list<Node>
 * @template U
 * @param T $nodes
 * @param U $any
 * @param T|null $maybe
 */
function reads(array $nodes, mixed $any, ?array $maybe): void
{
    foreach ($nodes as $i => $node) {
        echo $i + 1, get_class($node);
        echo get_class($nodes[$i]);
    }
    echo get_class($nodes[0]);
    foreach ($any as $x) {
        echo $x;
    }
    foreach ($maybe ?? [] as $x) {
        echo $x;
    }
    foreach (array_keys($nodes) as $k) {
        echo $k;
    }
    echo array_map(fn ($n) => $n->missing, $nodes);
}

/**
 * @template T of iterable<string, Node>
 * @param T $nodes
 */
function walks(iterable $nodes): void
{
    foreach ($nodes as $k => $node) {
        echo $k, $node;
    }
}

/**
 * @template T of array{a: Node, b?: Node}
 * @param T $shape
 */
function shaped(array $shape): void
{
    echo get_class($shape['a']);
    echo get_class($shape['b']);
    echo $shape['c'];
    if ($shape !== []) {
        echo $shape['a'];
    }
}

/**
 * @template T of list<Node>
 * @param T $nodes
 */
function checked(array $nodes): void
{
    if ($nodes !== []) {
        echo $nodes[0];
    }
    if (count($nodes) > 2) {
        echo $nodes[1];
    }
}

/**
 * @template T of \ArrayAccess<int, Node>
 * @param T $nodes
 */
function object(\ArrayAccess $nodes): void
{
    echo $nodes[0];
}
