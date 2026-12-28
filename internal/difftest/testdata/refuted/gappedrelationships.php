<?php

use Illuminate\Database\Eloquent\Model;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\JsonApi\JsonApiRequest;
use Illuminate\Http\Resources\JsonApi\JsonApiResource;

final class GappedModel extends Model {}

final class GappedResource extends JsonApiResource
{
    protected function compileResourceRelationships(JsonApiRequest $request): void
    {
        $this->loadedRelationshipsMap = [1 => [new JsonApiResource($this->resource), 'gapped', '1', true]];
    }

    public function toType(Request $request): string
    {
        return 'gapped';
    }
}

$model = new GappedModel();
$model->id = 1;

try {
    @(new GappedResource($model))->resolveIncludedResourceObjects(new JsonApiRequest());
} catch (Error $error) {
    return $error->getMessage() === 'Call to a member function includePreviouslyLoadedRelationships() on null';
}

return false;
