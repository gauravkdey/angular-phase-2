import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { AuthService } from '../../services/auth.service';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './dashboard.html',
  styles: [`
    .dashboard-container {
      padding: 2rem;
      max-width: 1200px;
      margin: 0 auto;
    }
    .welcome-header {
      margin-bottom: 2rem;
    }
    .welcome-header h1 {
      font-size: 2.5rem;
      background: linear-gradient(135deg, var(--primary-color), var(--accent-color));
      -webkit-background-clip: text;
      -webkit-text-fill-color: transparent;
      margin-bottom: 0.5rem;
    }
    .stats-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
      gap: 1.5rem;
      margin-bottom: 2rem;
    }
    .stat-card {
      padding: 1.5rem;
    }
    .stat-card h3 {
      color: #cbd5e1;
      font-size: 1rem;
      margin-bottom: 0.5rem;
    }
    .stat-card .value {
      font-size: 2rem;
      font-weight: 700;
    }
    .admin-panel {
      margin-top: 2rem;
      border: 1px solid rgba(239, 68, 68, 0.3);
      background: rgba(239, 68, 68, 0.05);
    }
  `]
})
export class Dashboard implements OnInit {
  dashboardData: any = null;
  adminData: any = null;
  error = '';
  
  constructor(
    private http: HttpClient,
    public authService: AuthService
  ) {}

  ngOnInit() {
    this.fetchDashboardData();
    if (this.authService.currentUserRole() === 'Admin') {
      this.fetchAdminData();
    }
  }

  fetchDashboardData() {
    this.http.get('http://localhost:8080/api/protected/dashboard').subscribe({
      next: (data) => {
        this.dashboardData = data;
      },
      error: (err) => {
        this.error = 'Failed to load dashboard data';
      }
    });
  }

  fetchAdminData() {
    this.http.get('http://localhost:8080/api/protected/admin/dashboard').subscribe({
      next: (data) => {
        this.adminData = data;
      },
      error: (err) => {
        console.error('Failed to fetch admin data', err);
      }
    });
  }
}
