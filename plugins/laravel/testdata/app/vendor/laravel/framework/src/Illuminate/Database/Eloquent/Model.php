<?php
namespace Illuminate\Database\Eloquent;

abstract class Model
{
    /** @use HasCollection<\Illuminate\Database\Eloquent\Collection<array-key, static & self>> */
    use HasCollection;

    /** @var class-string<\Illuminate\Database\Eloquent\Builder<*>> */
    protected static string $builder = Builder::class;

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public static function query()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<*> */
    public function newEloquentBuilder($query)
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public function newQuery()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public function newModelQuery()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public function newQueryWithoutRelationships()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public function newQueryWithoutScopes()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public function newQueryWithoutScope($scope)
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public function newQueryForRestoration($ids)
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public static function on($connection = null)
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public static function onWriteConnection()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public static function with($relations)
    {
    }

    /** @return class-string<\Illuminate\Database\Eloquent\Builder>|false */
    protected function resolveCustomBuilderClass()
    {
        return static::resolveClassAttribute(\Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder::class, 'builderClass') ?? false;
    }

    protected static function resolveClassAttribute(string $attributeClass, ?string $property = null, ?string $class = null)
    {
    }

    /** @return int */
    protected function increment($column, $amount = 1, array $extra = [])
    {
    }

    protected static function isScopeMethodWithAttribute(string $method)
    {
    }

    public function __get($key)
    {
    }

    public function __call($method, $parameters)
    {
    }

    public static function __callStatic($method, $parameters)
    {
    }
}
