@extends('layouts.app')
@use('App\Models\User')
@use('App\Models\Post', 'Entry')
@use('App\Models\{Tag, Topic}')
{{-- a comment with $hidden and @if --}}
@php
    $total = 0;
    $rows = User::all()
@endphp
@php($one = 1)
<p title="{{ $title }}">{!! $raw !!} {{{ $old }}} @{{ untouched }} a@if.example @@if($x)</p>
@if ($total > 0 && strlen(")") === 1)
    {{ $total }}
@elseif($one)
    one
@else
    none
@endif
@unless($user->isAdmin()) no @endunless
@isset($user, $title) set @endisset
@empty($rows) empty @endempty
@foreach ($rows as $key => $row)
    @continue($row->hidden)
    {{ $loop->index }} {{ $row->name }}
    @break(2)
@endforeach
@forelse($user->posts as $post)
    <li>{{ $post->title ?? '}' }}</li>
    @continue
@empty
    <li>nothing</li>
@endforelse
@for ($i = 0; $i < 3; $i++) {{ $i }} @endfor
@while (false) @endwhile
@switch($total)

    @case(1)
        one
        @break

    @case(Entry::MAX)
        most
        @break

    @default
        other
@endswitch
@can('update', $post) edit @elsecan('view', $post) view @else no @endcan
@auth in @endauth
@guest('web') out @elseguest('api') api @endguest
@error('email', 'login') {{ $message }} @enderror
@env('local') @endenv
@once <script></script> @endonce
@pushIf($total, 'scripts') <script></script> @elsePush('scripts') @endPushIf
@include('shop.cart', ['items' => $rows])
@includeWhen($total, 'shop.total')
@class(['a', 'b' => $total])
@json($rows)
@csrf
@verbatim
    @if($never) {{ $never }}
@endverbatim
<x-alert type="error" :message="$title" :$user ::class="{ 'a': js }" @click="open = !open" data-x="{{ $total }}">
    <x-slot:footer :attributes="$user->attributes"> : "no" </x-slot>
</x-alert>
<x-button :disabled='$total > 1'/>
<a :href="notPHP">vue</a>
<?php $plain = 1; ?>
<?= $plain ?>
@datetime($post->created_at)
@disk('local') local @elsedisk('s3') s3 @enddisk
@unknown($nothing)
@unset($plain)
