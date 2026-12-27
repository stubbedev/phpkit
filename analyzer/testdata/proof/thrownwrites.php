<?php

declare(strict_types=1);

namespace ThrownWrites;

final class Refusal extends \RuntimeException
{
    public function __construct(Holder $holder)
    {
        parent::__construct();
        $holder->state = 2;
    }
}

final class Counted extends \RuntimeException
{
    public function __construct()
    {
        parent::__construct();
        Counter::$counted->thrown = 2;
    }
}

final class Missing extends \RuntimeException
{
}

final class Holder
{
    public int $state = 0;
    private ?\ArrayObject $rows = null;

    public function rows(): \ArrayObject
    {
        return $this->rows ?? throw new Missing();
    }

    public function readsOnly(): int
    {
        $this->rows = new \ArrayObject();
        $this->state = 1;
        $this->rows();
        \assert($this->state === 1);

        return $this->rows->count();
    }

    public function refuse(bool $refused): void
    {
        if ($refused) {
            throw new Refusal($this);
        }
    }

    public function catchesItself(bool $refused): void
    {
        try {
            if ($refused) {
                throw new Refusal($this);
            }
        } catch (Refusal) {
        }
    }

    public function returnsFinally(bool $refused): void
    {
        try {
            $this->refuse($refused);
        } finally {
            return;
        }
    }

    /** @return list<bool> */
    public function unchanged(bool $refused): array
    {
        $this->state = 1;
        $this->refuse($refused);

        return [$this->state === 1];
    }

    /** @return list<bool> */
    public function changed(bool $refused): array
    {
        $this->state = 1;
        $this->catchesItself($refused);
        $all = [$this->state === 1];
        $this->state = 1;
        $this->returnsFinally($refused);
        $all[] = $this->state === 1;
        $this->state = 1;
        try {
            $this->refuse($refused);
        } catch (Refusal) {
            $all[] = $this->state === 1;
        }
        $all[] = $this->state === 1;
        $this->state = 1;
        try {
            $this->refuse($refused);
        } catch (Refusal) {
        } finally {
            $all[] = $this->state === 1;
        }

        return $all;
    }
}

final class Count
{
    public int $thrown = 0;
}

final class Counter
{
    public static Count $counted;

    public function refuse(bool $refused): void
    {
        if ($refused) {
            throw new Counted();
        }
    }

    public function catchesItself(bool $refused): void
    {
        try {
            if ($refused) {
                throw new Counted();
            }
        } catch (Counted) {
        }
    }

    public function returnsFinally(bool $refused): void
    {
        try {
            $this->refuse($refused);
        } finally {
            return;
        }
    }

    /** @return list<bool> */
    public function unchanged(Count $count, bool $refused): array
    {
        self::$counted = $count;
        $count->thrown = 1;
        $this->refuse($refused);

        return [$count->thrown === 1];
    }

    /** @return list<bool> */
    public function changed(Count $count, bool $refused): array
    {
        self::$counted = $count;
        $count->thrown = 1;
        $this->catchesItself($refused);
        $all = [$count->thrown === 1];
        $count->thrown = 1;
        $this->returnsFinally($refused);
        $all[] = $count->thrown === 1;
        $count->thrown = 1;
        try {
            $this->refuse($refused);
        } catch (Counted) {
            $all[] = $count->thrown === 1;
        }
        $all[] = $count->thrown === 1;
        $count->thrown = 1;
        try {
            $this->refuse($refused);
        } catch (Counted) {
        } finally {
            $all[] = $count->thrown === 1;
        }

        return $all;
    }
}
