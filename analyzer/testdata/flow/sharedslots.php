<?php
declare(strict_types=1);

namespace SharedSlots;

class Stmt { /** @var Stmt[]|null */ public ?array $stmts = null; }
final class NS extends Stmt {}
final class Halt extends Stmt {}
/** @param Stmt[] $stmts
 * @return Stmt[] */
function moved(array $stmts): array {
    $resultStmts = [];
    $targetStmts = &$resultStmts;
    $last = null;
    foreach ($stmts as $stmt) {
        if ($stmt instanceof NS) {
            if ($last !== null) { echo 1; }
            if ($stmt->stmts === null) {
                $stmt->stmts = [];
                $targetStmts = &$stmt->stmts;
                $resultStmts[] = $stmt;
            } else {
                $resultStmts[] = $stmt;
                $targetStmts = &$resultStmts;
            }
            $last = $stmt;
        } elseif ($stmt instanceof Halt) {
            $resultStmts[] = $stmt;
        } else {
            $targetStmts[] = $stmt;
        }
    }
    return $resultStmts;
}
final class Held { public ?int $count = null; }

/** @param Held[] $all */
function counted(array $all): bool
{
    $kept = new Held();
    $count = &$kept->count;
    foreach ($all as $held) {
        $kept = $held;
        $count = &$kept->count;
    }
    $count = 3;

    return $kept->count === 'three';
}

/** @param Stmt[] $stmts
 * @return Stmt[] */
function split(array $stmts): array {
    $result = [];
    $target = &$result;
    foreach ($stmts as $stmt) {
        if ($stmt->stmts === null) {
            $stmt->stmts = [];
            $target = &$stmt->stmts;
        }
        $target[] = $stmt;
    }
    return $result;
}

function both(Stmt $stmt, bool $inner): bool {
    $result = [];
    $target = &$result;
    if ($inner) {
        $target = &$stmt->stmts;
    }
    $target = [$stmt];

    return $result === [];
}
