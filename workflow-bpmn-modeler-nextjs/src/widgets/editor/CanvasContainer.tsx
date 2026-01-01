"use client";

import React, { useEffect, useRef } from "react";

interface CanvasContainerProps {
  onCanvasRef?: (canvas: HTMLCanvasElement) => void;
  width?: number;
  height?: number;
  className?: string;
}

/**
 * Canvas container for the BPMN-like editor
 * Handles canvas initialization and sizing
 */
export const CanvasContainer = React.forwardRef<
  HTMLCanvasElement,
  CanvasContainerProps
>(
  (
    {
      onCanvasRef,
      width = 1200,
      height = 600,
      className = "",
    },
    ref
  ) => {
    const containerRef = useRef<HTMLDivElement>(null);
    const canvasRef = useRef<HTMLCanvasElement>(null);

    useEffect(() => {
      if (canvasRef.current) {
        if (onCanvasRef) {
          onCanvasRef(canvasRef.current);
        }
      }

      // Handle resize
      const handleResize = () => {
        if (
          canvasRef.current &&
          containerRef.current &&
          containerRef.current.parentElement
        ) {
          const rect = containerRef.current.parentElement.getBoundingClientRect();
          canvasRef.current.width = rect.width;
          canvasRef.current.height = rect.height;
        }
      };

      window.addEventListener("resize", handleResize);
      // Initial size
      setTimeout(handleResize, 100);

      return () => window.removeEventListener("resize", handleResize);
    }, [onCanvasRef]);

    return (
      <div
        ref={containerRef}
        className={`relative w-full h-full bg-gray-50 ${className}`}
        style={{ width, height }}
      >
        <canvas
          ref={canvasRef}
          className="absolute inset-0 bg-white"
          width={width}
          height={height}
        />
      </div>
    );
  }
);

CanvasContainer.displayName = "CanvasContainer";
