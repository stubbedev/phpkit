<?php

namespace Symfony\UX\TwigComponent;

final class AnonymousComponent
{
    private array $props;

    public function mount($props = []): void {}
    public function getProps(): array {}
}
