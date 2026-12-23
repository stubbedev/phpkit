<?php

final class TakesUnbound
{
    /** @var list<\Countable> */
    public array $counted;

    public function __construct(\Countable ...$counted)
    {
        $this->counted = $counted;
    }
}

return (new \Illuminate\Container\Container())->make(TakesUnbound::class)->counted === [];
