<?php

namespace Checks\LocatedServices;

use LogicException;

interface Clock
{
}

interface Mailer
{
}

final class Both implements Clock, Mailer
{
}

final class Services
{
    public function __construct(private Clock $clock, private Mailer $mailer, private Both $both)
    {
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function matched(string $name): object
    {
        return match ($name) {
            Clock::class => $this->clock,
            Mailer::class => $this->mailer,
            Both::class => $this->both,
            default => throw new LogicException($name),
        };
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function shared(string $name): object
    {
        return match ($name) {
            Clock::class, Mailer::class => $this->both,
            default => new $name(),
        };
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function switched(string $name): object
    {
        if ($name === Clock::class) {
            return $this->clock;
        }
        switch ($name) {
            case Mailer::class:
                return $this->mailer;
        }

        throw new LogicException($name);
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T|null
     */
    public function chosen(string $name): ?object
    {
        return $name === Clock::class ? $this->clock : null;
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function swapped(string $name): object
    {
        return match ($name) {
            Clock::class => $this->mailer,
            Mailer::class => $this->clock,
            default => throw new LogicException($name),
        };
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function shares(string $name): object
    {
        return match ($name) {
            Clock::class, Mailer::class => $this->clock,
            default => throw new LogicException($name),
        };
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function guessed(string $name): object
    {
        return $name === Clock::class ? $this->clock : $this->mailer;
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function renamed(string $name): object
    {
        $name = Clock::class;

        return match ($name) {
            Clock::class => $this->clock,
        };
    }
}

$services = new Services(new Both(), new Both(), new Both());
var_dump($services->matched(Mailer::class) instanceof Mailer, $services->shared(Clock::class) instanceof Clock, $services->switched(Mailer::class) instanceof Mailer, $services->chosen(Clock::class) instanceof Clock);
