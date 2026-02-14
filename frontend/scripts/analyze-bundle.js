#!/usr/bin/env bun

// Bundle analysis script for Gatekeeper Frontend
// Analyzes built files and provides performance insights

import { readdirSync, statSync } from 'fs';
import { join } from 'path';

console.log('🔍 Gatekeeper Frontend Bundle Analysis\n');

// Analyze Next.js build output
const buildDir = '.next';
const staticDir = join(buildDir, 'static');

function formatBytes(bytes) {
  if (bytes === 0) return '0 Bytes';
  const k = 1024;
  const sizes = ['Bytes', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function analyzeDirectory(dir, label) {
  try {
    const files = readdirSync(dir, { recursive: true });
    const jsFiles = files.filter(f => f.endsWith('.js'));
    const cssFiles = files.filter(f => f.endsWith('.css'));

    let totalSize = 0;
    let jsSize = 0;
    let cssSize = 0;

    for (const file of files) {
      const filePath = join(dir, file);
      try {
        const stats = statSync(filePath);
        if (stats.isFile()) {
          totalSize += stats.size;
          if (file.endsWith('.js')) jsSize += stats.size;
          if (file.endsWith('.css')) cssSize += stats.size;
        }
      } catch (e) {
        // Skip files that can't be accessed
      }
    }

    console.log(`📦 ${label}`);
    console.log(`   Total files: ${files.length}`);
    console.log(`   JavaScript: ${jsFiles.length} files (${formatBytes(jsSize)})`);
    console.log(`   CSS: ${cssFiles.length} files (${formatBytes(cssSize)})`);
    console.log(`   Total size: ${formatBytes(totalSize)}\n`);

    return { totalSize, jsSize, cssSize, fileCount: files.length };
  } catch (e) {
    console.log(`❌ Could not analyze ${label}: ${e.message}\n`);
    return { totalSize: 0, jsSize: 0, cssSize: 0, fileCount: 0 };
  }
}

// Analyze different build outputs
const nextBuild = analyzeDirectory('.next/static', 'Next.js Static Assets');

// Analyze Bun bundle if it exists
let bunBundle = { totalSize: 0, jsSize: 0, cssSize: 0, fileCount: 0 };
try {
  bunBundle = analyzeDirectory('dist', 'Bun Native Bundle');
} catch (e) {
  console.log('ℹ️  Bun native bundle not found (run `bun run dev:bun` first)\n');
}

// Performance recommendations
console.log('🚀 Performance Insights');
console.log('======================');

if (nextBuild.jsSize > 1024 * 1024) { // 1MB
  console.log('⚠️  Large JavaScript bundle detected - consider code splitting');
}

if (bunBundle.fileCount > 0) {
  const improvement = ((nextBuild.totalSize - bunBundle.totalSize) / nextBuild.totalSize * 100);
  if (improvement > 0) {
    console.log(`✅ Bun native bundling is ${improvement.toFixed(1)}% smaller than Next.js build`);
  }
}

console.log(`\n📊 Bundle Comparison:`);
console.log(`   Next.js build: ${formatBytes(nextBuild.totalSize)}`);
console.log(`   Bun bundle: ${formatBytes(bunBundle.totalSize)}`);

const recommendations = [
  '• Use Bun\'s native bundler for faster development builds',
  '• Monitor bundle sizes regularly with this analysis script',
  '• Consider lazy loading for large components',
  '• Optimize images and static assets'
];

console.log('\n💡 Recommendations:');
recommendations.forEach(rec => console.log(rec));

console.log('\n✨ Analysis complete!');