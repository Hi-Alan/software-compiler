<?php

use Illuminate\Support\Facades\Route;

Route::get('/', function () {
    return view('welcome');
});

// Health probe used by smoke tests / deployments (no view, no auth).
Route::get('/health', function () {
    return response()->json(['status' => 'ok']);
});

// Track A SPA host (Blade same-origin shell). Frontend router history mode
// means any non-API deep link under /panel must fall back to the host view;
// auth gating itself is handled client-side by the router guard chain.
Route::get('/panel/{any?}', function () {
    return view('app');
})->where('any', '.*');
