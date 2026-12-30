{{-- @inject('hidden', 'App\Models\Product') --}}
@inject('product', 'App\Models\Product')
@inject('found', \App\Models\Product::class)
@inject('config', 'config')
@inject('view', 'Illuminate\\View\\Factory')
{{ $product->nope }} {{ $found->nope }} {{ $config->nope }} {{ $view->nope }} {{ $hidden->nope }}
