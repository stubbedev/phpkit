<?php

namespace Uses\Linked;

class Node
{
    private ?Node $next = null;
    private ?Node $previous = null;
    private ?Node $parent = null;

    public function __destruct() {}

    public function detach(): void { $this->next = null; }

    public function insertAfter(Node $sibling): void
    {
        $sibling->detach();
        $sibling->next = $this->next;
        if ($sibling->next) {
            $sibling->next->previous = $sibling;
        }
        $sibling->previous = $this;
        $this->next = $sibling;
        if (!$sibling->next && $sibling->parent) {
            $sibling->parent->next = $sibling;
        }
    }
}
