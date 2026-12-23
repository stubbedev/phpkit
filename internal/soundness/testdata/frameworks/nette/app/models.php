<?php

namespace App;

use Nette\SmartObject;

/**
 * @property-read string $label
 */
final class Mailer
{
    use SmartObject;

    /** @var array<callable> */
    public array $onSend = [];

    public function __construct(private string $name = 'mail')
    {
    }

    public function getLabel(): string
    {
        return $this->name;
    }

    public function send(string $to): bool
    {
        $this->onSend($to);

        return $to !== '';
    }
}

final class Clock
{
    public function hour(): int
    {
        return 12;
    }
}

final class ClockFactory
{
    public static function create(): Clock
    {
        return new Clock();
    }
}
