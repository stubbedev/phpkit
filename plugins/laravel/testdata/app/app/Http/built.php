<?php
namespace App\Http;

use App\Models\Built;

function built(Built\ByAttribute $attributed, Built\ByHasBuilder $hasBuilder): void
{
    $byProperty = Built\ByProperty::query();
    $byPropertyChild = Built\ByPropertyChild::query();
    $byAttribute = Built\ByAttribute::query();
    $byAttributeChild = Built\ByAttributeChild::query();
    $byNamedArgument = Built\ByNamedArgument::query();
    $byString = Built\ByString::query();
    $byTrait = Built\ByTrait::query();
    $attributeOverProperty = Built\AttributeOverProperty::query();
    $notABuilder = Built\NotABuilder::query();
    $byHasBuilder = Built\ByHasBuilder::query();
    $byHasBuilderChild = Built\ByHasBuilderChild::query();
    $byGenericHasBuilder = Built\ByGenericHasBuilder::query();
    $byBareHasBuilder = Built\ByBareHasBuilder::query();
    $hasBuilderOverAttribute = Built\HasBuilderOverAttribute::query();
    $methodOverAttribute = Built\MethodOverAttribute::query();
    $untypedMethod = Built\UntypedMethod::query();
    $static = Built\ByAttribute::where('a', 1);
    $staticProperty = Built\ByProperty::where('a', 1);
    $trending = Built\ByProperty::trending();
    $trendingFirst = Built\ByNamedArgument::trending()->first();
    $own = Built\ByAttribute::popular();
    $scopeOverProtected = Built\ByAttribute::hidden();
    $scopeOverQuery = Built\ByAttribute::count();
    $dynamic = Built\ByAttribute::whereTitle('x');
    $newQuery = $attributed->newQuery();
    $newModelQuery = $attributed->newModelQuery();
    $newQueryWithoutRelationships = $attributed->newQueryWithoutRelationships();
    $newQueryWithoutScopes = $attributed->newQueryWithoutScopes();
    $newQueryWithoutScope = $attributed->newQueryWithoutScope('x');
    $newQueryForRestoration = $attributed->newQueryForRestoration([1]);
    $on = Built\ByAttribute::on('x');
    $onWrite = Built\ByAttribute::onWriteConnection();
    $with = Built\ByAttribute::with('x');
    $traitQuery = $hasBuilder->newQuery();
    $traitWith = Built\ByHasBuilder::with('x');
}
