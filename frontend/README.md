# Frontend - Course Registration System

Hệ thống giao diện người dùng (Frontend) cho hệ thống đăng ký học phần. Xây dựng bằng **Next.js 16** với **React 19**, **TypeScript**, **Tailwind CSS** và **React Query**.

## 🚀 Yêu cầu hệ thống

- **Node.js**: >= 18.x
- **pnpm**: >= 8.x (hoặc npm/yarn/bun)
- **Backend services** chạy ở: `http://localhost:8081`

## 📦 Cài đặt

### 1. Clone và vào thư mục frontend

```bash
cd frontend
```

### 2. Cài đặt dependencies

```bash
pnpm install
# hoặc
npm install
```

### 3. Cấu hình biến môi trường

Tạo file `.env.local` từ `.env.example`:

```bash
cp .env.example .env.local
```

**Cấu hình trong `.env.local`:**

```env
# URL API backend (thay đổi nếu backend chạy ở port khác)
NEXT_PUBLIC_API_URL=http://localhost:8081

# (Tùy chọn) Sử dụng dữ liệu mock cho testing
# NEXT_PUBLIC_USE_MOCK_PERIODS=true
```

## 🎯 Chạy ứng dụng

### Development mode (với hot reload)

```bash
pnpm dev
```

Truy cập: [http://localhost:3000](http://localhost:3000)

### Production mode

**Build:**

```bash
pnpm build
```

**Chạy:**

```bash
pnpm start
```

## 📝 Lint & Code Quality

**Kiểm tra linter:**

```bash
pnpm lint
```

## 🎨 Storybook (Component Development)

**Chạy Storybook:**

```bash
pnpm storybook
```

Truy cập: [http://localhost:6006](http://localhost:6006)

**Build Storybook:**

```bash
pnpm build-storybook
```

## 🏗️ Cấu trúc dự án

```
frontend/
├── app/                    # Next.js App Router
│   ├── [locale]/          # Tập trung các trang theo ngôn ngữ
│   │   ├── auth/          # Trang đăng nhập
│   │   └── dkmh/          # Trang quản lý đăng ký
│   ├── api/               # API routes
│   ├── layout.tsx         # Root layout
│   └── page.tsx           # Home page
├── src/
│   ├── entities/          # Business entities
│   ├── features/          # Features
│   ├── pages/             # Pages components
│   ├── shared/            # Shared utilities, hooks, API clients
│   └── widgets/           # Reusable UI components
├── public/                # Static assets
├── package.json
├── tsconfig.json
├── tailwind.config.js     # Tailwind CSS config
├── next.config.ts         # Next.js config
└── vitest.config.ts       # Unit tests config
```

## 🔑 Tính năng chính

- **🌍 Đa ngôn ngữ**: Hỗ trợ tiếng Việt và tiếng Anh (next-intl)
- **🔐 Xác thực**: Đăng nhập / Đăng ký
- **📚 Đăng ký học phần**: Quản lý đăng ký các học phần
- **📊 Quản lý kỳ học**: Xem danh sách kỳ học
- **🎨 UI Components**: Thư viện component xây dựng bằng Radix UI + Tailwind
- **⚡ React Query**: Quản lý state server & caching
- **📝 Form Validation**: Validation form với React Hook Form + Zod

## 🔌 Dependencies chính

| Package                 | Mục đích                 |
| ----------------------- | ------------------------ |
| `next`                  | Framework chính          |
| `react` / `react-dom`   | Core React library       |
| `next-intl`             | Đa ngôn ngữ              |
| `@tanstack/react-query` | Server state management  |
| `react-hook-form`       | Form management          |
| `zod`                   | Schema validation        |
| `tailwindcss`           | CSS framework            |
| `@radix-ui/*`           | Accessible UI components |
| `react-toastify`        | Notifications            |
| `lucide-react`          | Icons                    |

## 🧪 Testing

**Chạy unit tests:**

```bash
pnpm test
```

**Xem coverage:**

```bash
pnpm test:coverage
```

<!-- ## 🐳 Docker

**Build Docker image:**

```bash
docker build -t course-registration-fe .
```

**Chạy container:**

```bash
docker run -p 3000:3000 course-registration-fe
```

**Sử dụng Docker Compose:**

```bash
docker-compose up
```

## 🚀 Deployment

### Vercel (Recommended)

1. Push code lên GitHub
2. Connect repository tới Vercel
3. Vercel tự động deploy khi có push tới main branch

### Azure / AWS / DigitalOcean

**Build static export:**

```bash
# Cập nhật next.config.ts với: output: 'export'
pnpm build
# Output ở folder: out/
```

## 📋 Workflow phát triển

### 1. Tạo feature branch

```bash
git checkout -b feature/your-feature-name
```

### 2. Cài dependencies (nếu thêm)

```bash
pnpm add package-name
```

### 3. Phát triển & Test

```bash
pnpm dev        # Chạy dev server
pnpm lint       # Kiểm tra code quality
```

### 4. Build & Test production

```bash
pnpm build
pnpm start
```

### 5. Commit & Push

```bash
git add .
git commit -m "feat: mô tả tính năng"
git push origin feature/your-feature-name
``` -->

## ⚙️ Biến môi trường

| Biến                           | Mô tả             | Giá trị mặc định        |
| ------------------------------ | ----------------- | ----------------------- |
| `NEXT_PUBLIC_API_URL`          | URL backend API   | `http://localhost:8081` |
| `NEXT_PUBLIC_USE_MOCK_PERIODS` | Dùng dữ liệu mock | `false`                 |
| `NODE_ENV`                     | Environment       | `development`           |

## 🐛 Troubleshooting

### Port 3000 đã được sử dụng

```bash
# Linux/Mac
lsof -i :3000
kill -9 <PID>

# Windows
netstat -ano | findstr :3000
taskkill /PID <PID> /F
```

### Backend không kết nối

- Kiểm tra `NEXT_PUBLIC_API_URL` trong `.env.local`
- Đảm bảo backend service chạy ở cổng 8081
- Kiểm tra CORS settings trên backend

### Module không tìm thấy

```bash
rm -rf node_modules pnpm-lock.yaml
pnpm install
```

## 📚 Tài liệu thêm

- [Next.js Documentation](https://nextjs.org/docs)
- [React Documentation](https://react.dev)
- [Tailwind CSS](https://tailwindcss.com/docs)
- [React Query Docs](https://tanstack.com/query/latest)
- [React Hook Form](https://react-hook-form.com)
- [Zod Validation](https://zod.dev)
