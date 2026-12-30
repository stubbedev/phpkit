<?php

namespace Twig;

class Environment
{
    public function render(string $name, array $context = []): string {}
    public function display(string $name, array $context = []): void {}
    public function addGlobal(string $name, mixed $value): void {}
    public function load(string $name): TemplateWrapper {}
}
