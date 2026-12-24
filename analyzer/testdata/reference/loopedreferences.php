<?php

namespace LoopedReferences;

class Node
{
}
class Leaf extends Node
{
}

/** @param-out Node $n */
function swap(Node &$n): bool
{
    $n = new Node();

    return true;
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @param-out T $nodes
 */
function viaCall(array &$nodes): void
{
    foreach ($nodes as &$node) {
        if (swap($node) === false) {
            return;
        }
    }
    unset($node);
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @param-out T $nodes
 */
function viaAssign(array &$nodes): void
{
    foreach ($nodes as &$node) {
        $node = new Node();
    }
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function viaOffset(array $nodes): array
{
    foreach ($nodes as $k => $node) {
        $nodes[$k] = new Node();
    }

    return $nodes;
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function viaRefReturn(array $nodes): array
{
    foreach ($nodes as &$node) {
        $node = new Node();
    }

    return $nodes;
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function readOnly(array $nodes): array
{
    foreach ($nodes as &$node) {
        echo get_class($node);
    }

    return $nodes;
}

/**
 * @param list<Leaf> $nodes
 * @param-out list<Leaf> $nodes
 */
function plain(array &$nodes): void
{
    foreach ($nodes as &$node) {
        swap($node);
    }
}

/**
 * @template T of Node
 * @param T $n
 * @param-out T $n
 */
function single(Node &$n): void
{
    $n = new Node();
}

/**
 * @param list<string> $queue
 * @param-out list<never> $queue
 */
function drain(array &$queue): void
{
    while ($queue) {
        array_pop($queue);
    }
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function checkedFirst(array $nodes): array
{
    if ($nodes !== []) {
        foreach ($nodes as &$node) {
            $node = new Node();
        }
    }

    return $nodes;
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function sometimes(array $nodes, bool $b): array
{
    foreach ($nodes as &$node) {
        if ($b) {
            $node = new Node();
            break;
        }
    }

    return $nodes;
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function readUntilFound(array $nodes): array
{
    foreach ($nodes as &$node) {
        if ($node instanceof Leaf) {
            break;
        }
    }

    return $nodes;
}

/**
 * @template T as array<Node>
 * @param T $nodes
 * @return T
 */
function insideLoop(array $nodes): array
{
    foreach ($nodes as &$node) {
        $node = new Node();

        return $nodes;
    }

    return $nodes;
}

/**
 * @param list<Leaf> $nodes
 * @return list<Leaf>
 */
function insidePlainLoop(array $nodes): array
{
    foreach ($nodes as &$node) {
        $node = new Node();

        return $nodes;
    }

    return $nodes;
}
