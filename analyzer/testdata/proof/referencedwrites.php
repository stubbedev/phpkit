<?php
namespace ReferencedWrites;

final class Leaf {}
final class Node {}

final class Tree
{
    /** @var list<Leaf> */
    public array $leaves = [];
    /** @var array<int, int> */
    public array $counts = [];

    public function replaced(): void
    {
        foreach ($this->leaves as &$leaf) {
            $leaf = new Node();
        }
    }

    public function renewed(): void
    {
        foreach ($this->leaves as &$leaf) {
            $leaf = new Leaf();
        }
    }

    public function counted(): void
    {
        $count = &$this->counts[0];
        $count = 'many';
    }

    public function incremented(): void
    {
        $count = &$this->counts[0];
        $count = 2;
    }
}
