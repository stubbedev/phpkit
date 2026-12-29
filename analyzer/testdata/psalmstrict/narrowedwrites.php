<?php

namespace PsalmStrict\NarrowedWrites;

abstract class Stmt
{
    public ?string $trait = null;
}

final class Space extends Stmt
{
    /** @var list<Stmt>|null */
    public ?array $stmts = null;

    /** @var list<Stmt> */
    public array $inner = [];
}

final class Halt extends Stmt
{
}

/** @param Stmt[] $stmts */
function each(array $stmts): void
{
    foreach ($stmts as $stmt) {
        if ($stmt instanceof Space) {
            foreach ($stmt->inner as &$inner) {
                $inner = new Halt();
            }
        }
    }
}

/**
 * @param Stmt[] $stmts
 * @return Stmt[]
 */
function moved(array $stmts): array
{
    $result = [];
    $target = &$result;
    foreach ($stmts as $stmt) {
        if ($stmt instanceof Space) {
            if ($stmt->stmts === null) {
                $stmt->stmts = [];
                $target = &$stmt->stmts;
                $result[] = $stmt;
            } else {
                $result[] = $stmt;
                $target = &$result;
            }
        } elseif ($stmt instanceof Halt) {
            $result[] = $stmt;
        } else {
            $target[] = $stmt;
        }
    }

    return $result;
}

class Resource
{
    public function __get(string $name): mixed
    {
        return $name;
    }
}

final class Nested extends Resource
{
    public int $depth = 0;
}

function nested(Resource $resource): void
{
    $resource->depth = 1;
}
