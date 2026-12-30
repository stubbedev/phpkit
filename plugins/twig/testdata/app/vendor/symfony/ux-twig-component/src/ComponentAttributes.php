<?php

namespace Symfony\UX\TwigComponent;

final class ComponentAttributes implements \Stringable
{
    public function __toString(): string {}
    public function render(string $attribute): ?string {}
    /** @return array<string, string|bool> */
    public function all(): array {}
    public function defaults(iterable $attributes): self {}
    public function only(string ...$keys): self {}
    public function without(string ...$keys): self {}
    public function has(string $attribute): bool {}
}
