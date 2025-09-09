#!/usr/bin/env python3
"""
CorgiRPC Benchmark Chart Generator

This script generates performance charts from benchmark CSV data.
"""

import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import argparse
import sys

def load_data(csv_file):
    """Load benchmark data from CSV file."""
    try:
        df = pd.read_csv(csv_file)
        return df
    except Exception as e:
        print(f"Error loading data: {e}")
        sys.exit(1)

def plot_latency_distribution(df, output_file=None):
    """Plot latency distribution."""
    plt.figure(figsize=(12, 6))
    
    plt.subplot(1, 2, 1)
    plt.hist(df['avg_latency_ms'], bins=50, alpha=0.7, label='Average')
    plt.hist(df['p95_latency_ms'], bins=50, alpha=0.7, label='P95')
    plt.hist(df['p99_latency_ms'], bins=50, alpha=0.7, label='P99')
    plt.xlabel('Latency (ms)')
    plt.ylabel('Frequency')
    plt.title('Latency Distribution')
    plt.legend()
    
    plt.subplot(1, 2, 2)
    plt.boxplot([df['avg_latency_ms'], df['p95_latency_ms'], df['p99_latency_ms']], 
                labels=['Avg', 'P95', 'P99'])
    plt.ylabel('Latency (ms)')
    plt.title('Latency Box Plot')
    
    if output_file:
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
    plt.show()

def plot_throughput_timeline(df, output_file=None):
    """Plot throughput over time."""
    plt.figure(figsize=(12, 6))
    
    if 'timestamp' in df.columns:
        df['timestamp'] = pd.to_datetime(df['timestamp'])
        plt.plot(df['timestamp'], df['requests_per_second'])
        plt.xlabel('Time')
    else:
        plt.plot(df.index, df['requests_per_second'])
        plt.xlabel('Sample')
    
    plt.ylabel('Requests per Second')
    plt.title('Throughput Over Time')
    plt.grid(True, alpha=0.3)
    
    if output_file:
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
    plt.show()

def plot_error_rate(df, output_file=None):
    """Plot error rate."""
    plt.figure(figsize=(10, 6))
    
    if 'timestamp' in df.columns:
        df['timestamp'] = pd.to_datetime(df['timestamp'])
        plt.plot(df['timestamp'], df['error_rate'] * 100)
        plt.xlabel('Time')
    else:
        plt.plot(df.index, df['error_rate'] * 100)
        plt.xlabel('Sample')
    
    plt.ylabel('Error Rate (%)')
    plt.title('Error Rate Over Time')
    plt.grid(True, alpha=0.3)
    
    if output_file:
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
    plt.show()

def main():
    parser = argparse.ArgumentParser(description='Generate CorgiRPC benchmark charts')
    parser.add_argument('csv_file', help='CSV file containing benchmark data')
    parser.add_argument('--output', '-o', help='Output directory for charts')
    parser.add_argument('--format', '-f', default='png', choices=['png', 'pdf', 'svg'])
    
    args = parser.parse_args()
    
    df = load_data(args.csv_file)
    
    # Set style
    plt.style.use('seaborn')
    
    # Generate charts
    if args.output:
        plot_latency_distribution(df, f"{args.output}/latency.{args.format}")
        plot_throughput_timeline(df, f"{args.output}/throughput.{args.format}")
        plot_error_rate(df, f"{args.output}/errors.{args.format}")
    else:
        plot_latency_distribution(df)
        plot_throughput_timeline(df)
        plot_error_rate(df)

if __name__ == "__main__":
    main()