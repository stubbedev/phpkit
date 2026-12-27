<?php

namespace Agreed\SteppedReferences;

final class Tree
{
    /**
     * @param list<string> $path
     * @return array<mixed>
     */
    public function leafAt(array $path, int $depth): array
    {
        $tree = [];
        $node = &$tree;
        foreach ($path as $at => $name) {
            if ($at === $depth) {
                $node[$name] = 'leaf';
            } else {
                $node[$name] = [];
                $node = &$node[$name];
            }
        }

        return $tree;
    }

    /**
     * @param array<mixed> $tree
     * @param list<string> $path
     * @return array<mixed>
     */
    public function grownAt(array $tree, array $path, int $depth): array
    {
        $node = &$tree;
        foreach ($path as $at => $name) {
            if ($at !== $depth) {
                if (!is_array($node[$name] ?? null)) {
                    $node[$name] = [];
                }
                $node = &$node[$name];
            }
        }
        $node['last'] = 1;

        return $tree;
    }

    /**
     * @param array<mixed> $tree
     * @param list<string> $path
     */
    public function read(array $tree, array $path): mixed
    {
        $node = &$tree;
        foreach ($path as $name) {
            $node = &$node[$name];
        }

        return $node;
    }
}
