<?php

namespace AnnotatedReferences;

abstract class TypeNode
{
}

final class ListNode extends TypeNode
{
}

final class ShapeNode extends TypeNode
{
}

final class Resolver
{
    /**
     * @template T as TypeNode
     * @param T $node
     * @param-out T $node
     */
    public function named(TypeNode &$node): bool
    {
        if ($node instanceof ShapeNode) {
            /** @var T $node */
            $node = new ListNode();
        }
        return true;
    }

    /**
     * @template T as TypeNode
     * @param T $node
     * @param-out T $node
     */
    public function lone(TypeNode &$node): bool
    {
        if ($node instanceof ShapeNode) {
            /** @var T */
            $node = new ListNode();
        }
        return true;
    }

    /**
     * @param-out TypeNode $node
     */
    public function wide(TypeNode &$node): bool
    {
        /** @var ListNode $node */
        $node = $this->make();
        return true;
    }

    private function make(): TypeNode
    {
        return new ListNode();
    }
}
