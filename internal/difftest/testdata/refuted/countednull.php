<?php

use Illuminate\Database\Eloquent\Model;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\JsonApi\JsonApiRequest;
use Illuminate\Http\Resources\JsonApi\JsonApiResource;

final class CountedModel extends Model {}

final class UncompiledResource extends JsonApiResource
{
    protected function compileResourceRelationships(JsonApiRequest $request): void {}

    public function toType(Request $request): string
    {
        return 'counted';
    }
}

$model = new CountedModel();
$model->id = 1;

try {
    (new UncompiledResource($model))->resolveIncludedResourceObjects(new JsonApiRequest());
} catch (TypeError $error) {
    return $error->getTrace()[0]['function'] === 'resolveIncludedResourceObjects' && str_starts_with($error->getMessage(), 'count(): Argument #1');
}

return false;
