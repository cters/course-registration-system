import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@shared/lib/cn";
import styles from "./table.module.css";

const tableRoot = cva(styles.table, {
  variants: {
    size: {
      sm: styles.size_sm,
      md: styles.size_md,
      lg: styles.size_lg,
    },
    gap: {
      none: styles.gap_none,
      xs: styles.gap_xs,
      sm: styles.gap_sm,
      md: styles.gap_md,
      lg: styles.gap_lg,
    },

    separate: {
      true: styles.separate,
      false: "",
    },
    /** bo góc ô đầu/cuối cho “card row” */
    // roundCells: {
    //   true: styles.round_cells,
    //   false: "",
    // },
    /** tô màu header */
    // coloredHeader: {
    //   true: styles.head_colored,
    //   false: "",
    // },
  },
  defaultVariants: {
    size: "lg",
    gap: "none",
    // bordered: false,
    // rounded: false,
    // responsive: false,
    separate: false,
    // roundCells: false,
    // coloredHeader: false,
  },
});

type TableElementVariants = VariantProps<typeof tableRoot>;

interface TableElementProps
  extends React.HTMLAttributes<HTMLTableElement>, TableElementVariants {
  bordered?: boolean;
  rounded?: boolean;
  responsive?: boolean;
  ref?: React.Ref<HTMLTableElement>;
}

export const TableElement: React.FC<TableElementProps> = ({
  children,
  bordered,
  rounded,
  responsive,
  className,
  size,
  gap,
  separate,
  ref,
  ...props
}) => {
  return (
    <table
      ref={ref}
      border={bordered ? 1 : undefined}
      className={cn(
        styles.table,
        responsive && styles.table_responsive,
        rounded && styles.rounded,
        bordered && styles.border,
        tableRoot({
          size,
          gap,
          separate,
        }),
        className,
      )}
      {...props}
    >
      {children}
    </table>
  );
};
TableElement.displayName = "Table";

// Colgroup Helper
interface ColGroupProps {
  widths: string[];
}

export const ColGroup: React.FC<ColGroupProps> = ({ widths }) => (
  <colgroup>
    {widths.map((width, idx) => (
      <col key={idx} style={{ width }} />
    ))}
  </colgroup>
);

// Table Header
interface TableHeadProps {
  columns: string[];
  colored?: boolean;
  className?: string;
}

export const TableHead: React.FC<TableHeadProps> = ({
  columns,
  colored,
  className,
}) => (
  <thead className={cn(colored ? className : "")}>
    <tr className={cn(colored ? styles.colored : "")}>
      {columns.map((col, idx) => (
        <th key={idx}>{col}</th>
      ))}
    </tr>
  </thead>
);

export type ColumnDef<T> = {
  key: keyof T | string;
  label: string;
  width?: string;
  className?: string;
  headerClassName?: string;
  render?: (value: any, row: T) => React.ReactNode;

  labelKey?: string; // Dùng để map i18n
};

type WidthMap<T> = Partial<Record<ColumnDef<T>["key"], string>>;

export const withWidths = <T,>(
  cols: ColumnDef<T>[],
  widths: WidthMap<T>,
): ColumnDef<T>[] =>
  cols.map((c) => (widths[c.key] ? { ...c, width: widths[c.key] } : c));

interface TableProps<T> extends TableElementVariants {
  columns: ColumnDef<T>[];
  data: T[];
  bordered?: boolean;
  rounded?: boolean;
  responsive?: boolean;
  coloredHeader?: boolean;
  tableRef?: React.Ref<HTMLTableElement>;
  className?: string;
  rowClassName?: string | ((row: T, index: number) => string);

  label?: string;
}

export function Table<T extends Record<string, any>>({
  columns,
  data,

  size,
  gap,
  bordered = false,
  rounded = false,
  coloredHeader = false,
  responsive = false,

  tableRef,
  className,
  rowClassName,
  label,

  ...rest
}: TableProps<T>) {
  const widths = columns.map((col) => col.width || "auto");
  const labels = columns.map((col) => col.label);

  return (
    <TableElement
      bordered={bordered}
      rounded={rounded}
      responsive={responsive}
      size={size}
      gap={gap}
      ref={tableRef}
      className={className}
      data-label={label}
      aria-label={label}
      {...rest}
    >
      <ColGroup widths={widths} />
      <TableHead
        columns={labels}
        colored={coloredHeader}
        className={styles.colored}
      />

      <tbody>
        {data.map((row, rowIdx) => {
          const dynamicRowClass =
            typeof rowClassName === "function"
              ? rowClassName(row, rowIdx)
              : rowClassName;

          return (
            <tr key={rowIdx} className={cn(dynamicRowClass)}>
              {columns.map((col, colIdx) => {
                const value = row[col.key as keyof T];
                const content = col.render ? col.render(value, row) : value;
                return (
                  <td
                    key={colIdx}
                    data-label={labels[colIdx]}
                    data-type={col.labelKey ?? labels[colIdx]}
                    className={cn(col.className)}
                  >
                    {content}
                  </td>
                );
              })}
            </tr>
          );
        })}
      </tbody>
    </TableElement>
  );
}
