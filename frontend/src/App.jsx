import { Routes, Route } from 'react-router-dom'
import './App.css'
import Modal from 'react-modal'
import MainPage from './pages/MainPage'
import AccountPage from './pages/AccountPage'
import VerifyEmail from './pages/EmailVerified'

function App() {
  return (
    <Routes>
      <Route path="/" element={<MainPage />} />
      <Route path="/account" element={<AccountPage />} />
      <Route path="/verify-email" element={<VerifyEmail />} />
    </Routes>
  )
}

export default App

Modal.setAppElement('#root')