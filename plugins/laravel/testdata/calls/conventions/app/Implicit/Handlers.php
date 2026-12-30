<?php

namespace App\Implicit\Handlers;

use Illuminate\Contracts\Support\Arrayable;
use Illuminate\Contracts\Support\Renderable;
use Illuminate\Database\Eloquent\Model;

final class Show
{
    public function __invoke(): void
    {
    }
}

final class Binder
{
    public function bind(string $value): mixed
    {
        return null;
    }
}

final class Task
{
    public function __invoke(): void
    {
    }

    public function perform(): void
    {
    }
}

final class Policy
{
    public function __invoke(): bool
    {
        return true;
    }
}

final class Rule
{
    public function validate(): bool
    {
        return true;
    }

    public function swap(): string
    {
        return '';
    }
}

final class Composer
{
    public function compose(): void
    {
    }
}

final class Step
{
    public function handle(mixed $passable, \Closure $next): mixed
    {
        return $next($passable);
    }

    public function process(mixed $passable, \Closure $next): mixed
    {
        return $next($passable);
    }

    public function __invoke(mixed $passable, \Closure $next): mixed
    {
        return $next($passable);
    }
}

final class Stage
{
    public function __invoke(mixed $passable, \Closure $next): mixed
    {
        return $next($passable);
    }
}

final class Handler
{
    public function handle(object $command): void
    {
    }
}

final class User extends Model
{
    public function toArray()
    {
        return parent::toArray();
    }
}

final class Report implements Arrayable
{
    public function toArray()
    {
        return [];
    }
}

final class Page implements Renderable
{
    public function render()
    {
        return '';
    }
}

final class Wallet implements \JsonSerializable
{
    public function jsonSerialize(): mixed
    {
        return [];
    }
}

final class Money
{
    public function __toString(): string
    {
        return '';
    }
}
