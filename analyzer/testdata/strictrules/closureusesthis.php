<?php

namespace Strict\ClosureUsesThis;

interface Named
{
}

class Node
{
    public function name(): string
    {
        return 'node';
    }

    /** @return list<\Closure> */
    public function reported(int $times): array
    {
        $self = $this;
        $other = $self;

        return [
            function () use ($self): string { return $self->name(); },
            function () use ($times, $other): string { return str_repeat($other->name(), $times); },
            function () use (&$self): string { return $self->name(); },
            function () use ($self): \Closure { return function () use ($self): string { return $self->name(); }; },
        ];
    }

    public function narrowed(): ?\Closure
    {
        $self = $this;

        return $this instanceof Named ? function () use ($self): string { return $self->name(); } : null;
    }

    /** @return list<\Closure|null> */
    public function needed(Node $node, bool $flag): array
    {
        $self = $this;
        $copy = clone $this;
        $either = $flag ? $this : $node;

        return [
            static function () use ($self): string { return $self->name(); },
            fn (): string => $self->name(),
            function () use ($node): string { return $node->name(); },
            function () use ($copy): string { return $copy->name(); },
            function () use ($either): string { return $either->name(); },
            \Closure::bind(function () use ($self): string { return $self->name() . $this->name(); }, $node),
            \Closure::bind(function () use ($self): \Closure {
                return function () use ($self): string { return $self->name() . $this->name(); };
            }, $node),
        ];
    }
}
