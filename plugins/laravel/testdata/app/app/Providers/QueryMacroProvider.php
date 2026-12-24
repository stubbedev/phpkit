<?php
namespace App\Providers;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Query\Builder as Query;

class QueryMacroProvider
{
    public function boot(): void
    {
        Builder::macro('globalMacro', fn (): int => 1);
        Query::macro('queryMacro', fn (): int => 1);
    }

    public function extend(Builder $builder): void
    {
        $builder->macro('localMacro', fn (Builder $builder, int $size): Builder => $builder);
    }
}
