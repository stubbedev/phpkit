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

class Closure_
{
}

class Arrow_
{
}

class Function_
{
}

/** @template-covariant TFunction of Closure_|Function_|Arrow_ */
abstract class Analyzed
{
    /** @param TFunction $function */
    public function __construct(public readonly Closure_|Function_|Arrow_ $function)
    {
    }

    public function branches(): void
    {
        if ($this instanceof ClosureAnalyzed && $this->function instanceof Closure_) {
            return;
        } elseif ($this instanceof ClosureAnalyzed && $this->function instanceof Arrow_) {
            return;
        }
    }

    public function single(): void
    {
        if ($this instanceof ClosureAnalyzed && $this->function instanceof Arrow_) {
            return;
        }
    }
}

/** @extends Analyzed<Closure_|Arrow_> */
final class ClosureAnalyzed extends Analyzed
{
}

function bound(ClosureAnalyzed $analyzed): void
{
    \PHPStan\dumpType($analyzed->function);
}

interface Message
{
    /** @return static */
    public function withBody(string $body): Message;
}

trait MessageTrait
{
    /** @return static */
    public function withBody(string $body): Message
    {
        return clone $this;
    }
}

final class Request implements Message
{
    use MessageTrait;
}
