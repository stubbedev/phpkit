<?php

namespace App\Modules;

use Illuminate\Support\ServiceProvider;

abstract class ModuleServiceProvider extends ServiceProvider
{
    protected const VIEWS = 'views';

    protected string $prefix = 'module';

    abstract protected static function basePath(): string;

    abstract protected function viewNamespace(): string;

    public function boot(): void
    {
        $this->loadViewsFrom(static::basePath() . '/' . self::VIEWS, $this->viewNamespace());
        $this->loadViewComponentsAs($this->prefix, $this->components());
    }

    protected function components(): array
    {
        return [];
    }
}
