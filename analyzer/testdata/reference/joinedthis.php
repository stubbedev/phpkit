<?php

namespace JoinedThis;

interface Node
{
}
class Clo implements Node
{
}
class Arr implements Node
{
}
class Met implements Node
{
}

/** @template-covariant T as Clo|Arr|Met */
abstract class Fun
{
    /** @var T */
    protected Node $function;

    /** @param T $f */
    public function __construct(Node $f)
    {
        $this->function = $f;
    }

    public function joined(): int
    {
        if ($this instanceof CloFun) {
            echo 1;
        }

        return $this->function instanceof Met ? 1 : 2;
    }

    public function joinedDeep(): int
    {
        if ($this instanceof CloFun && $this->function instanceof Clo) {
            echo 1;
        } elseif ($this instanceof CloFun && $this->function instanceof Arr) {
            echo 2;
        }

        return $this->function instanceof Met ? 1 : 2;
    }

    public function nullable(?int $s): int
    {
        $over = $this->function instanceof Met && $s !== null ? [1] : [];
        if ($over !== [] && $this->function instanceof Met) {
            return 1;
        }

        return 2;
    }

    public function written(?int $s): int
    {
        $over = $this->function instanceof Met && $s !== null ? [1] : [];
        if ($this instanceof CloFun) {
            $this->n = 2;
        }
        if ($over !== [] && $this->function instanceof Met) {
            return 1;
        }

        return 2;
    }

    public int $n = 1;
}

/** @extends Fun<Clo|Arr> */
final class CloFun extends Fun
{
}
