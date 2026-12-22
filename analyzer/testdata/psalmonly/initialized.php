<?php

namespace App\Initialized;

class Published
{
    private int $counted;
    protected string $named;
    protected string $sealed;
    protected string $hidden;

    public function __construct()
    {
        $this->counted = 1;
        $this->name();
        $this->seal();
        $this->hide();
        echo $this->counted;
    }

    public function name(): void
    {
        $this->named = 'a';
    }

    final public function seal(): void
    {
        $this->sealed = 'a';
    }

    private function hide(): void
    {
        $this->hidden = 'a';
    }
}

class Shared
{
    protected string $named;

    public function __construct()
    {
        $this->name();
    }

    public function name(): void
    {
        $this->named = 'a';
    }
}

final class Closed
{
    private string $named;

    public function __construct()
    {
        $this->name();
    }

    public function name(): void
    {
        $this->named = 'a';
        echo $this->named;
    }
}

class Heir extends Shared
{
    private string $own;

    public function __construct()
    {
        parent::__construct();
        $this->own = 'a';
        echo $this->own;
    }
}

class Hidden
{
    protected string $named;
    protected string $kept;

    public function __construct()
    {
        $this->name();
        $this->keep();
    }

    private function name(): void
    {
        $this->named = 'a';
    }

    public function keep(): void
    {
        $this->kept = 'a';
    }
}

class HiddenHeir extends Hidden
{
}

class HiddenTwin extends Hidden
{
    public function __construct()
    {
        parent::__construct();
        $this->name();
    }

    private function name(): void
    {
        echo 'a';
    }
}

class Overriding extends Hidden
{
    public function __construct()
    {
        parent::__construct();
    }

    #[\Override]
    public function keep(): void
    {
        echo 'a';
    }
}
