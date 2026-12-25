<?php

namespace App\ConstructorPaths;

abstract class Base
{
    protected \stdClass $held;

    public function __construct(?\stdClass $held = null)
    {
        if ($held === null) {
            $this->held = new \stdClass();
        } else {
            $this->hold($held);
            $this->check();
        }
    }

    public function hold(\stdClass $held): void
    {
        $this->held = $held;
    }

    public function check(): void
    {
        if (\func_num_args() > 9) {
            throw new \LogicException();
        }
    }

    public function held(): \stdClass
    {
        return $this->held;
    }
}

class Keeps extends Base
{
}

class Drops extends Base
{
    public function hold(\stdClass $held): void
    {
    }
}

class HoldsSometimes extends Base
{
    public function hold(\stdClass $held): void
    {
        if ($held == new \stdClass()) {
            return;
        }
        parent::hold($held);
    }
}

class Refuses extends Base
{
    public function hold(\stdClass $held): void
    {
        throw new \LogicException();
    }
}

class Demands extends Base
{
    public function hold(\stdClass $held): void
    {
    }

    public function check(): void
    {
        if (!isset($this->held)) {
            throw new \LogicException();
        }
    }
}

class Stops extends Base
{
    public function hold(\stdClass $held): void
    {
    }

    public function check(): void
    {
        $this->stop();
    }

    private function stop(): void
    {
        exit(1);
    }
}

class Waits extends Base
{
    private int $count;

    public function __construct(?\stdClass $held = null)
    {
        $this->count = 1;
        parent::__construct($held);
    }

    public function count(): int
    {
        return $this->count;
    }
}

final class Settled extends Base
{
    private int $count;

    public function __construct(?\stdClass $held = null)
    {
        $this->count = 1;
        parent::__construct($held);
    }

    public function count(): int
    {
        return $this->count;
    }
}

final class Chained
{
    protected \stdClass $held;

    public function __construct()
    {
        $this->self()->hold();
    }

    public function self(): static
    {
        return $this;
    }

    public function hold(): static
    {
        $this->held = new \stdClass();

        return $this;
    }
}

final class Repeated
{
    protected \stdClass $held;

    public function __construct()
    {
        $this->hold(3);
    }

    public function hold(int $times): void
    {
        if ($times > 0) {
            $this->hold($times - 1);

            return;
        }
        $this->held = new \stdClass();
    }
}

final class Tested
{
    protected \stdClass $held;

    public function __construct(private bool $holds)
    {
        if ($this->hold()) {
            echo 1;
        }
    }

    public function hold(): bool
    {
        if ($this->holds) {
            $this->held = new \stdClass();
        }

        return true;
    }
}

trait Filling
{
    protected \stdClass $held;

    private function fill(bool $fills): void
    {
        if ($fills) {
            $this->held = new \stdClass();
        }
    }

    private function fillAlways(): void
    {
        self::fill(true);
        $this->held = new \stdClass();
    }
}

final class FillsSometimes
{
    use Filling;

    public function __construct(bool $fills)
    {
        $this->fill($fills);
    }
}

final class FillsAlways
{
    use Filling;

    public function __construct()
    {
        $this->fillAlways();
    }
}
