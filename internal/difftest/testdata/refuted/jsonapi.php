<?php

use Illuminate\Database\ConnectionResolver;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\SQLiteConnection;
use Illuminate\Http\Resources\JsonApi\AnonymousResourceCollection;
use Illuminate\Http\Resources\JsonApi\JsonApiRequest;
use Illuminate\Http\Resources\JsonApi\JsonApiResource;
use Illuminate\Http\Resources\JsonApi\RelationResolver;

$resource = new class(null) extends JsonApiResource {
    public function toRelationships($request): array
    {
        return ['one', 'many'];
    }

    public function toType($request): string
    {
        return 'models';
    }
};
$model = new class extends Model {
    public static string $resource;

    protected $table = 'models';

    public function toResource(?string $resourceClass = null): JsonApiResource
    {
        return new self::$resource($this);
    }

    public function one(): string
    {
        return 'one';
    }

    public function many(): string
    {
        return 'many';
    }
};
$model::$resource = $resource::class;
$created = static function (int $key) use ($model): Model {
    $new = new $model();
    $new->setAttribute('id', $key);

    return $new->setRelation('one', null)->setRelation('many', new Collection());
};

$resolver = Model::getConnectionResolver();
Model::setConnectionResolver(new ConnectionResolver(['none' => new SQLiteConnection(static fn () => null)]));
Model::getConnectionResolver()->setDefaultConnection('none');

try {
    $included = [];
    foreach (['', 'one', 'many', 'many.many', 'one,many.one', 'one.many,many.many.one'] as $include) {
        $root = $created(1);
        $children = [$created(2), $created(3)];
        foreach ($children as $child) {
            $child->setRelation('many', new Collection([$created($child->id * 10)]));
            $child->setRelation('one', $created($child->id * 100));
        }
        $root->setRelation('many', new Collection([...$children, $children[0]]))->setRelation('one', $children[1]);
        $request = JsonApiRequest::create('/?include='.$include);
        $given = new $resource($root);
        $given->loadMissingRequestedRelationshipsOn($request, new Collection([$root]));
        $given->resolve($request);
        $included[$include] = $given->resolveIncludedResourceObjects($request)->pluck('id')->sort()->values()->all();
    }
} finally {
    $resolver === null ? Model::unsetConnectionResolver() : Model::setConnectionResolver($resolver);
}

$children = [$created(2), $created(3)];
$resolved = (new RelationResolver('many', static fn () => new AnonymousResourceCollection($children, $resource::class)))->handle($created(1));

$everyone = ['2', '3', '20', '30', '200', '300'];

return $resolved->all() === $children && $included === [
    '' => [],
    'one' => ['3', '30', '300'],
    'many' => $everyone,
    'many.many' => $everyone,
    'one,many.one' => $everyone,
    'one.many,many.many.one' => $everyone,
];
