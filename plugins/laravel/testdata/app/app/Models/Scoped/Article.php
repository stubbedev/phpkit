<?php
namespace App\Models\Scoped;

use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

/** @method static Builder<static> scopeTagged(Builder $query, int $tag) */
class Article extends Model
{
    public function scopeActive($query, bool $flag = true): void
    {
    }

    public function scopeTotal($query): int
    {
        return 1;
    }

    /**
     * @param  Builder<static>  $query
     * @return Builder<static>
     */
    public function scopeTitled(Builder $query, string $title): Builder
    {
        return $query;
    }

    /**
     * @template T of object
     * @param  class-string<T>  $class
     * @param  T  $of
     */
    public function scopeOfClass($query, string $class, object $of): void
    {
    }

    public function scopeAnyOf($query): void
    {
        $values = func_get_args();
    }

    public function scopeCount($query): void
    {
    }

    #[Scope]
    protected function popular(Builder $query, int $votes): void
    {
    }

    #[Scope]
    public function shared(Builder $query): void
    {
    }

    protected function secret(Builder $query): void
    {
    }

    /** @return HasMany<Article, $this> */
    public function replies(): HasMany
    {
        return $this->hasMany(Article::class);
    }

    /** @return HasMany<Story, $this> */
    public function stories(): HasMany
    {
        return $this->hasMany(Story::class);
    }
}
