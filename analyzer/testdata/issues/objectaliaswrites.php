<?php

namespace App\ObjectAliasWrites;

final class Child
{
    public bool $flag = false;

    public function raise(): void
    {
        $this->flag = true;
    }
}

final class Owner
{
    public bool $done = false;

    /** @var list<int> */
    public array $items = [];

    public Child $child;

    public function __construct()
    {
        $this->child = new Child();
    }

    public function finish(): void
    {
        $this->done = true;
    }

    public function writtenThroughAlias(): void
    {
        $this->done = false;
        $alias = $this;
        $alias->done = true;
        if ($this->done) {
            echo 'done';
        }
    }

    public function writtenThroughHeldChild(): void
    {
        $this->child->flag = false;
        $child = $this->child;
        $child->flag = true;
        if ($this->child->flag) {
            echo 'raised';
        }
    }

    public function changedByAliasCall(): void
    {
        $this->done = false;
        $alias = $this;
        $alias->finish();
        if ($this->done) {
            echo 'finished';
        }
    }

    public function changedByHeldChildCall(): void
    {
        $this->child->flag = false;
        $child = $this->child;
        $child->raise();
        if ($this->child->flag) {
            echo 'raised';
        }
    }

    public function maybeAliased(bool $same): void
    {
        $other = $same ? $this : new self();
        $this->done = false;
        $other->done = true;
        if ($this->done) {
            echo 'maybe';
        }
    }

    public function aliasedInOneBranch(bool $same): void
    {
        if ($same) {
            $other = $this;
        } else {
            $other = new self();
        }
        $this->done = false;
        $other->done = true;
        if ($this->done) {
            echo 'maybe';
        }
    }

    public function aliasReplaced(): void
    {
        $this->done = false;
        $other = $this;
        $other = new self();
        $other->done = true;
        if ($this->done) {
            echo 'never';
        }
    }

    public function aliasesOutliveTheirSource(self $source): void
    {
        $first = $source;
        $second = $source;
        $source = new self();
        $second->done = false;
        $first->done = true;
        if ($second->done) {
            echo 'shared';
        }
    }

    public function appendedThroughAlias(): void
    {
        $this->items = [];
        $alias = $this;
        $alias->items[] = 1;
        if ($this->items === []) {
            echo 'empty';
        }
    }
}
