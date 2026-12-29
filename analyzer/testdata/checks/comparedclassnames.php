<?php

namespace Checks\ComparedClassNames;

interface Clock
{
    public function now(): int;
}

interface Mailer
{
    public function send(string $text): int;
}

final class FixedClock implements Clock
{
    public function now(): int
    {
        return 7;
    }
}

final class CountingMailer implements Mailer
{
    public function send(string $text): int
    {
        return strlen($text);
    }
}

final class Services
{
    public function __construct(private Mailer $mailer)
    {
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     */
    public function compared(string $name): int
    {
        if ($name === Clock::class) {
            return (int) abs($name);
        }

        return 1;
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     */
    public function switched(string $name): int
    {
        switch ($name) {
            case Mailer::class:
                return (int) abs($name);
        }

        return 1;
    }

    /**
     * @template T of Clock
     * @param class-string<T> $name
     */
    public function bounded(string $name): int
    {
        if ($name == FixedClock::class) {
            return strlen($name) + (new $name())->now();
        }

        return $this->mailer->send($name);
    }
}

$services = new Services(new CountingMailer());
print($services->bounded(FixedClock::class) . $services->compared(FixedClock::class) . $services->switched(FixedClock::class));
try {
    print($services->compared(Clock::class));
} catch (\TypeError) {
    print(' refused');
}
try {
    print($services->switched(Mailer::class));
} catch (\TypeError) {
    print(' refused');
}
