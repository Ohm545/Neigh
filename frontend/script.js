class ElderlyHelpApp {
    constructor() {
        this.currentUser = null;
        this.userLocation = null;
        this.isRecording = false;
        this.mediaRecorder = null;
        this.audioChunks = [];
        this.currentAudioBlob = null;
        
        this.initializeApp();
    }
    
    initializeApp() {
        // Check if user is already logged in
        const token = localStorage.getItem('auth_token');
        const user = localStorage.getItem('user_data');
        
        if (token && user) {
            this.currentUser = JSON.parse(user);
            this.showDashboard();
        } else {
            this.showAuthSection();
        }
        
        this.bindEvents();
    }
    
    bindEvents() {
        // Auth toggle buttons
        document.getElementById('signinBtn').addEventListener('click', () => this.showSigninForm());
        document.getElementById('signupBtn').addEventListener('click', () => this.showSignupForm());
        
        // Auth forms
        document.getElementById('signinForm').addEventListener('submit', (e) => this.handleSignin(e));
        document.getElementById('signupForm').addEventListener('submit', (e) => this.handleSignup(e));
        
        // Location button
        document.getElementById('getLocationBtn').addEventListener('click', () => this.getCurrentLocation());
        
        // Voice recording
        const recordBtn = document.getElementById('recordBtn');
        recordBtn.addEventListener('mousedown', () => this.startRecording());
        recordBtn.addEventListener('mouseup', () => this.stopRecording());
        recordBtn.addEventListener('mouseleave', () => this.stopRecording());
        recordBtn.addEventListener('touchstart', () => this.startRecording());
        recordBtn.addEventListener('touchend', () => this.stopRecording());
        
        // Audio controls
        document.getElementById('sendRequestBtn').addEventListener('click', () => this.sendHelpRequest());
        document.getElementById('retryRecordBtn').addEventListener('click', () => this.retryRecording());
        
        // Dashboard controls
        document.getElementById('signoutBtn').addEventListener('click', () => this.signOut());
        document.getElementById('signoutBtnHelper').addEventListener('click', () => this.signOut());
        document.getElementById('refreshRequestsBtn').addEventListener('click', () => this.loadHelperRequests());
    }
    
    showAuthSection() {
        document.getElementById('authSection').classList.remove('hidden');
        document.getElementById('elderDashboard').classList.add('hidden');
        document.getElementById('helperDashboard').classList.add('hidden');
    }
    
    showDashboard() {
        document.getElementById('authSection').classList.add('hidden');
        
        if (this.currentUser.role === 'elder') {
            document.getElementById('elderDashboard').classList.remove('hidden');
            document.getElementById('helperDashboard').classList.add('hidden');
            this.loadElderRequests();
        } else if (this.currentUser.role === 'helper') {
            document.getElementById('helperDashboard').classList.remove('hidden');
            document.getElementById('elderDashboard').classList.add('hidden');
            this.loadHelperRequests();
            this.updateRewardPoints();
        }
    }
    
    showSigninForm() {
        document.getElementById('signinBtn').classList.add('active');
        document.getElementById('signupBtn').classList.remove('active');
        document.getElementById('signinForm').classList.remove('hidden');
        document.getElementById('signupForm').classList.add('hidden');
    }
    
    showSignupForm() {
        document.getElementById('signupBtn').classList.add('active');
        document.getElementById('signinBtn').classList.remove('active');
        document.getElementById('signupForm').classList.remove('hidden');
        document.getElementById('signinForm').classList.add('hidden');
    }
    
    async handleSignin(e) {
        e.preventDefault();
        
        const email = document.getElementById('signinEmail').value;
        const password = document.getElementById('signinPassword').value;
        
        this.showLoading();
        
        try {
            const response = await fetch('/api/signin', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ email, password })
            });
            
            const data = await response.json();
            
            if (response.ok) {
                localStorage.setItem('auth_token', data.token);
                localStorage.setItem('user_data', JSON.stringify(data.user));
                this.currentUser = data.user;
                this.showDashboard();
                this.showMessage('Sign in successful!', 'success');
            } else {
                this.showMessage(data.error || 'Sign in failed', 'error');
            }
        } catch (error) {
            this.showMessage('Network error. Please try again.', 'error');
        }
        
        this.hideLoading();
    }
    
    async handleSignup(e) {
        e.preventDefault();
        
        const name = document.getElementById('signupName').value;
        const email = document.getElementById('signupEmail').value;
        const password = document.getElementById('signupPassword').value;
        const role = document.getElementById('userRole').value;
        
        if (!this.userLocation) {
            this.showMessage('Please allow location access first', 'error');
            return;
        }
        
        this.showLoading();
        
        try {
            const response = await fetch('/api/signup', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    name,
                    email,
                    password,
                    role,
                    location: this.userLocation
                })
            });
            
            const data = await response.json();
            
            if (response.ok) {
                localStorage.setItem('auth_token', data.token);
                localStorage.setItem('user_data', JSON.stringify(data.user));
                this.currentUser = data.user;
                this.showDashboard();
                this.showMessage('Account created successfully!', 'success');
            } else {
                this.showMessage(data.error || 'Sign up failed', 'error');
            }
        } catch (error) {
            this.showMessage('Network error. Please try again.', 'error');
        }
        
        this.hideLoading();
    }
    
    getCurrentLocation() {
        const statusEl = document.getElementById('locationStatus');
        statusEl.textContent = 'Getting your location...';
        
        if (navigator.geolocation) {
            navigator.geolocation.getCurrentPosition(
                (position) => {
                    this.userLocation = {
                        lat: position.coords.latitude,
                        lng: position.coords.longitude
                    };
                    statusEl.textContent = '✅ Location obtained successfully!';
                    statusEl.style.color = 'green';
                },
                (error) => {
                    statusEl.textContent = '❌ Location access denied. Please enable location services.';
                    statusEl.style.color = 'red';
                    console.error('Location error:', error);
                }
            );
        } else {
            statusEl.textContent = '❌ Geolocation is not supported by this browser.';
            statusEl.style.color = 'red';
        }
    }
    
    async startRecording() {
        if (this.isRecording) return;
        
        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            this.mediaRecorder = new MediaRecorder(stream);
            this.audioChunks = [];
            
            this.mediaRecorder.ondataavailable = (event) => {
                this.audioChunks.push(event.data);
            };
            
            this.mediaRecorder.onstop = () => {
                const audioBlob = new Blob(this.audioChunks, { type: 'audio/wav' });
                this.currentAudioBlob = audioBlob;
                this.showAudioPreview(audioBlob);
                
                // Stop all tracks
                stream.getTracks().forEach(track => track.stop());
            };
            
            this.mediaRecorder.start();
            this.isRecording = true;
            
            const recordBtn = document.getElementById('recordBtn');
            const statusEl = document.getElementById('recordingStatus');
            
            recordBtn.classList.add('recording');
            recordBtn.textContent = '🔴 Recording...';
            statusEl.textContent = 'Recording your voice message...';
            statusEl.style.color = '#28a745';
            
        } catch (error) {
            this.showMessage('Microphone access denied. Please allow microphone access.', 'error');
            console.error('Recording error:', error);
        }
    }
    
    stopRecording() {
        if (!this.isRecording) return;
        
        this.mediaRecorder.stop();
        this.isRecording = false;
        
        const recordBtn = document.getElementById('recordBtn');
        const statusEl = document.getElementById('recordingStatus');
        
        recordBtn.classList.remove('recording');
        recordBtn.textContent = '🎤 Hold to Record';
        statusEl.textContent = 'Recording completed!';
        statusEl.style.color = '#333';
    }
    
    showAudioPreview(audioBlob) {
        const audioUrl = URL.createObjectURL(audioBlob);
        const audioPlayer = document.getElementById('audioPlayer');
        const audioPreview = document.getElementById('audioPreview');
        
        audioPlayer.src = audioUrl;
        audioPreview.classList.remove('hidden');
    }
    
    retryRecording() {
        document.getElementById('audioPreview').classList.add('hidden');
        this.currentAudioBlob = null;
    }
    
    async sendHelpRequest() {
        if (!this.currentAudioBlob) {
            this.showMessage('No audio recorded', 'error');
            return;
        }
        
        if (!this.currentUser.location) {
            this.showMessage('Location not available', 'error');
            return;
        }
        
        this.showLoading();
        
        try {
            const formData = new FormData();
            formData.append('audio', this.currentAudioBlob, 'help_request.wav');
            formData.append('elderId', this.currentUser.id);
            formData.append('elderLat', this.currentUser.location.lat.toString());
            formData.append('elderLng', this.currentUser.location.lng.toString());
            
            const response = await fetch('/api/upload', {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
                },
                body: formData
            });
            
            const data = await response.json();
            
            if (response.ok) {
                this.showMessage('Help request sent successfully!', 'success');
                document.getElementById('audioPreview').classList.add('hidden');
                this.currentAudioBlob = null;
                this.loadElderRequests();
            } else {
                this.showMessage(data.error || 'Failed to send request', 'error');
            }
        } catch (error) {
            this.showMessage('Network error. Please try again.', 'error');
        }
        
        this.hideLoading();
    }
    
    async loadElderRequests() {
        // This would load the elder's requests from the backend
        // For now, we'll show a placeholder
        const requestsContainer = document.getElementById('elderRequests');
        requestsContainer.innerHTML = '<p>Loading your requests...</p>';
        
        // In a real implementation, you would fetch the elder's requests here
        setTimeout(() => {
            requestsContainer.innerHTML = '<p>No active requests. Record a voice message to create a help request!</p>';
        }, 1000);
    }
    
    async loadHelperRequests() {
        if (!this.currentUser || this.currentUser.role !== 'helper') return;
        
        this.showLoading();
        
        try {
            const response = await fetch(`/api/helper?userName=${this.currentUser.id}`, {
                headers: {
                    'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
                }
            });
            
            const data = await response.json();
            
            if (response.ok) {
                this.displayHelperRequests(data.requests || []);
            } else {
                this.showMessage(data.error || 'Failed to load requests', 'error');
            }
        } catch (error) {
            this.showMessage('Network error. Please try again.', 'error');
        }
        
        this.hideLoading();
    }
    
    displayHelperRequests(requests) {
        const container = document.getElementById('helpRequests');
        
        if (requests.length === 0) {
            container.innerHTML = '<p>No nearby help requests at the moment.</p>';
            return;
        }
        
        container.innerHTML = requests.map(request => `
            <div class="request-card">
                <div class="request-header">
                    <div class="request-title">${request.title}</div>
                    <div class="request-status status-${request.status}">${request.status}</div>
                </div>
                <div class="request-content">
                    <p><strong>Message:</strong> ${request.transcription}</p>
                    <audio src="${request.audioUrl}" class="request-audio" controls></audio>
                    <p><small>Created: ${new Date(request.createdAt).toLocaleString()}</small></p>
                </div>
                <div class="request-actions">
                    ${request.status === 'pending' ? 
                        `<button class="action-btn assign-btn" onclick="app.assignRequest('${request.id}')">Accept Request</button>` : 
                        request.status === 'assigned' && request.assignedHelper === this.currentUser.id ?
                        `<button class="action-btn claim-btn" onclick="app.claimReward('${request.id}')">Claim Reward</button>` : ''
                    }
                </div>
            </div>
        `).join('');
    }
    
    async assignRequest(requestId) {
        this.showLoading();
        
        try {
            const response = await fetch('/api/assignRequest', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
                },
                body: JSON.stringify({
                    requestId: requestId,
                    helperId: this.currentUser.id
                })
            });
            
            const data = await response.json();
            
            if (response.ok) {
                this.showMessage('Request accepted successfully!', 'success');
                this.loadHelperRequests();
            } else {
                this.showMessage(data.error || 'Failed to accept request', 'error');
            }
        } catch (error) {
            this.showMessage('Network error. Please try again.', 'error');
        }
        
        this.hideLoading();
    }
    
    async claimReward(requestId) {
        this.showLoading();
        
        try {
            const response = await fetch('/api/reward/claim', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
                },
                body: JSON.stringify({
                    helperId: this.currentUser.id,
                    requestId: requestId
                })
            });
            
            const data = await response.json();
            
            if (response.ok) {
                this.showMessage(`Reward claimed! New balance: ${data.newBalance} points`, 'success');
                this.updateRewardPoints();
                this.loadHelperRequests();
            } else {
                this.showMessage(data.error || 'Failed to claim reward', 'error');
            }
        } catch (error) {
            this.showMessage('Network error. Please try again.', 'error');
        }
        
        this.hideLoading();
    }
    
    updateRewardPoints() {
        if (this.currentUser && this.currentUser.role === 'helper') {
            document.getElementById('rewardPoints').textContent = this.currentUser.reward || 0;
        }
    }
    
    signOut() {
        localStorage.removeItem('auth_token');
        localStorage.removeItem('user_data');
        this.currentUser = null;
        this.showAuthSection();
        this.showMessage('Signed out successfully', 'success');
    }
    
    showLoading() {
        document.getElementById('loadingOverlay').classList.remove('hidden');
    }
    
    hideLoading() {
        document.getElementById('loadingOverlay').classList.add('hidden');
    }
    
    showMessage(message, type = 'info') {
        // Create a simple toast message
        const toast = document.createElement('div');
        toast.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            padding: 15px 20px;
            border-radius: 5px;
            color: white;
            font-weight: 600;
            z-index: 2000;
            max-width: 300px;
            word-wrap: break-word;
        `;
        
        switch (type) {
            case 'success':
                toast.style.backgroundColor = '#28a745';
                break;
            case 'error':
                toast.style.backgroundColor = '#dc3545';
                break;
            default:
                toast.style.backgroundColor = '#17a2b8';
        }
        
        toast.textContent = message;
        document.body.appendChild(toast);
        
        setTimeout(() => {
            if (toast.parentNode) {
                toast.parentNode.removeChild(toast);
            }
        }, 5000);
    }
}

// Initialize the app when the page loads
const app = new ElderlyHelpApp();